package service_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/bundle"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/staging"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// importClockOverride replaces the fixed clock of newImportStack for the test that sets it.
var importClockOverride outbound.Clock

// importStack is a complete in-memory server that can export and import.
type importStack struct {
	dir      string
	staging  *staging.Store
	store    *inmem.EventStore
	blobs    *memBlobStore
	counter  *inmem.MessageCounter
	factory  *service.Factory
	exp      *exportStack
	imp      *service.ImportService
	accesses *eventstore.IncidentAccessRepository
	incRepo  *eventstore.IncidentRepository
	msgRepo  *eventstore.MessageRepository
}

// flakyStore fails AppendReplicated on a chosen call, to interrupt an import.
type flakyStore struct {
	outbound.EventTransferStore
	calls, failOn int
}

func (f *flakyStore) AppendReplicated(
	ctx context.Context, id uuid.UUID, events []eventsourcing.Event,
) (outbound.Cursor, error) {
	f.calls++
	if f.calls == f.failOn {
		return nil, errors.New("disk full")
	}

	return f.EventTransferStore.AppendReplicated(ctx, id, events)
}

func newImportStack(t *testing.T, failOn int, global outbound.GlobalAccessChecker) *importStack {
	t.Helper()

	exp := newExportStack(t, true, nil)
	store := exp.store
	counter := inmem.NewMessageCounter()
	blobs := exp.blobs

	var clock outbound.Clock = fixedClock{t: testAt.Add(48 * time.Hour)}
	if importClockOverride != nil {
		clock = importClockOverride
	}

	opts := []service.FactoryOption{
		service.WithTransactor(inmem.NewTransactor()),
		service.WithClock(clock),
		service.WithIDs(inmem.UUIDGen{}),
		service.WithNotifier(inmem.NewNotifier()),
		service.WithMessageCounter(counter),
		service.WithIncidentHierarchyGuard(inmem.NewIncidentHierarchyGuard(store)),
		service.WithIncidentAccessRepository(eventstore.NewIncidentAccessRepository(store)),
		service.WithBlobStore(blobs),
	}
	if global != nil {
		opts = append(opts, service.WithGlobalAccessChecker(global))
	}

	factory := service.NewFactory(opts...)
	incRepo := eventstore.NewIncidentRepository(store)
	flaky := &flakyStore{EventTransferStore: store, failOn: failOn}

	dir := t.TempDir()
	stg, err := staging.New(dir)
	require.NoError(t, err)

	imp := factory.ImportService(t.Context(), service.ImportDeps{
		Events: flaky, Codec: bundle.Codec{}, Staging: stg, Incidents: incRepo,
		Transfers:  eventstore.NewIncidentTransferRepository(store),
		Linker:     factory.IncidentService(incRepo, eventstore.NewLayerRepository(store)),
		InstanceID: "dest", Version: "test",
	})

	return &importStack{
		dir: dir, staging: stg, store: store, blobs: blobs, counter: counter, factory: factory, exp: exp, imp: imp,
		accesses: eventstore.NewIncidentAccessRepository(store), incRepo: incRepo,
		msgRepo: eventstore.NewMessageRepository(store),
	}
}

// exported returns a bundle of a seeded incident of the stack's export side.
func (s *importStack) exported(t *testing.T) (shared.IncidentID, []byte) {
	t.Helper()

	id, _ := seedExportIncident(t, s.exp, pngBytes)

	var out bytes.Buffer

	_, err := s.exp.transfer.ExportIncident(ctx(), id, inbound.ExportOptions{WithAttachments: true}, &out, testActor)
	require.NoError(t, err)

	return id, out.Bytes()
}

func (s *importStack) upload(t *testing.T, data []byte) uuid.UUID {
	t.Helper()

	st, err := s.imp.BeginImport(ctx(), testActor)
	require.NoError(t, err)

	// Two chunks, to exercise the resumable upload.
	half := len(data) / 2
	_, err = s.imp.AppendImportChunk(ctx(), st.ID, 0, bytes.NewReader(data[:half]), testActor)
	require.NoError(t, err)
	_, err = s.imp.AppendImportChunk(ctx(), st.ID, int64(half), bytes.NewReader(data[half:]), testActor)
	require.NoError(t, err)

	return st.ID
}

func (s *importStack) confirm(t *testing.T, id uuid.UUID, opts inbound.ImportOptions) inbound.ImportStatus {
	t.Helper()

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)

	_, err = s.imp.ConfirmImport(ctx(), id, opts, testActor)
	require.NoError(t, err)

	s.imp.Wait()

	st, err := s.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)

	return st
}

func (s *importStack) eventsOf(t *testing.T, id shared.IncidentID) []eventsourcing.Event {
	t.Helper()

	var (
		all    []eventsourcing.Event
		cursor outbound.Cursor
	)

	for {
		batch, next, err := s.store.ReadIncident(ctx(), uuid.UUID(id), cursor, 100)
		require.NoError(t, err)

		if len(batch) == 0 {
			return all
		}

		cursor = next

		all = append(all, batch...)
	}
}

func contentEvents(events []eventsourcing.Event) []eventsourcing.Event {
	var out []eventsourcing.Event

	for _, e := range events {
		if e.StreamType != "IncidentAccess" && e.StreamType != "IncidentTransfer" {
			out = append(out, e)
		}
	}

	return out
}

func TestImportService_CopyIntoTheSameServer(t *testing.T) {
	s := newImportStack(t, 0, nil)
	src, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	require.NotNil(t, st.IncidentID)
	assert.NotEqual(t, src, *st.IncidentID, "a copy gets its own ID")
	assert.Equal(t, "Übung", st.Preview.IncidentName)

	srcEvents, copyEvents := contentEvents(s.eventsOf(t, src)), contentEvents(s.eventsOf(t, *st.IncidentID))
	assert.Len(t, copyEvents, len(srcEvents))

	for _, e := range copyEvents {
		assert.NotContains(t, srcEvents, e)
		assert.Contains(t, e.Metadata, eventsourcing.OriginMetadataKey, "imported events record where they came from")
	}

	// The importer owns it, and the audit trail says where it came from.
	acc, err := s.accesses.Load(ctx(), *st.IncidentID)
	require.NoError(t, err)
	assert.True(t, acc.IsOwner(testActor.Sub))

	// The next message continues the numbering instead of starting over.
	next, err := s.counter.Next(ctx(), *st.IncidentID)
	require.NoError(t, err)
	assert.Equal(t, 2, next)

	// The attachment travelled to the new key.
	assert.Equal(t, 2, s.blobs.count())
}

func TestImportService_VerbatimIsRefusedWhereTheIncidentExists(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)
	id := s.upload(t, data)

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)

	_, err = s.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportVerbatim}, testActor)
	require.ErrorIs(t, err, shared.ErrImportExists)
}

func TestImportService_VerbatimOnAnotherServerKeepsEveryHash(t *testing.T) {
	src := newImportStack(t, 0, nil)
	srcID, data := src.exported(t)

	dst := newImportStack(t, 0, nil)
	id := dst.upload(t, data)

	st := dst.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportVerbatim})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	assert.Equal(t, srcID, *st.IncidentID)

	want, got := contentEvents(src.eventsOf(t, srcID)), contentEvents(dst.eventsOf(t, srcID))
	require.Len(t, got, len(want))

	for i := range want {
		wh, err := eventsourcing.CanonicalHash(want[i])
		require.NoError(t, err)
		gh, err := eventsourcing.CanonicalHash(got[i])
		require.NoError(t, err)
		assert.Equal(t, wh, gh, "event %d", i)
	}
}

func TestImportService_VerbatimStoresTheFileUnderTheKeyOfItsOwnAttachment(t *testing.T) {
	src := newImportStack(t, 0, nil)
	srcID, data := src.exported(t)

	dst := newImportStack(t, 0, nil)
	st := dst.confirm(t, dst.upload(t, data), inbound.ImportOptions{Mode: inbound.ImportVerbatim})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	require.Equal(t, srcID, *st.IncidentID)

	require.Equal(t, 1, dst.blobs.count())

	for key := range readBundle(t, data).blobs {
		assert.True(t, strings.HasPrefix(key, "incidents/"+srcID.String()+"/"), key)

		rc, err := dst.blobs.Get(ctx(), key)
		require.NoError(t, err, "the file is where the attachment says it is")
		require.NoError(t, rc.Close())
	}
}

// rewriteBundle writes a bundle again after change altered what the reader found in it, the way a
// partner who builds a bundle by hand would.
func rewriteBundle(t *testing.T, data []byte, change func(c *collector)) []byte {
	t.Helper()

	c := readBundle(t, data)
	change(c)

	var out bytes.Buffer

	w, err := bundle.Codec{}.NewWriter(&out, true)
	require.NoError(t, err)
	require.NoError(t, w.WriteHeader(c.header))
	require.NoError(t, w.WriteEvents(c.events))

	for key, content := range c.blobs {
		require.NoError(t, w.WriteBlob(
			outbound.BundleBlob{StorageKey: key, ContentType: "image/png", Size: int64(len(content))},
			bytes.NewReader(content),
		))
	}

	require.NoError(t, w.Close())

	return out.Bytes()
}

// renameKey makes the attachment events and the file of c use another storage key.
func renameKey(t *testing.T, c *collector, from, to string, events bool) {
	t.Helper()

	c.blobs[to] = append([]byte(nil), c.blobs[from]...)
	delete(c.blobs, from)

	if !events {
		return
	}

	for i, e := range c.events {
		raw, ok := e.Data.(jsontext.Value)
		require.True(t, ok)

		c.events[i].Data = jsontext.Value(bytes.ReplaceAll(raw, []byte(from), []byte(to)))
	}
}

func TestImportService_VerbatimRefusesAKeyThatIsNotOfItsOwnAttachment(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, c *collector, own, victim string)
	}{
		{
			name: "a file under the key of another incident's attachment",
			change: func(t *testing.T, c *collector, own, victim string) {
				t.Helper()
				renameKey(t, c, own, victim, false)
			},
		},
		{
			name: "an attachment and its file under the key of another incident's attachment",
			change: func(t *testing.T, c *collector, own, victim string) {
				t.Helper()
				renameKey(t, c, own, victim, true)
			},
		},
		{
			name: "a file that no attachment of the incident adds",
			change: func(t *testing.T, c *collector, own, _ string) {
				t.Helper()
				renameKey(t, c, own, own[:strings.LastIndex(own, "/")+1]+uuid.NewString(), false)
			},
		},
		{
			name: "an attachment whose key is not derived from its own ID",
			change: func(t *testing.T, c *collector, own, _ string) {
				t.Helper()
				renameKey(t, c, own, own[:strings.LastIndex(own, "/")+1]+uuid.NewString(), true)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// This server holds the incident and the file the bundle of another incident goes for.
			s := newImportStack(t, 0, nil)
			_, victim := seedExportIncident(t, s.exp, pngBytes)

			src := newImportStack(t, 0, nil)
			srcID, data := src.exported(t)

			var own string
			for key := range readBundle(t, data).blobs {
				own = key
			}

			crafted := rewriteBundle(t, data, func(c *collector) {
				// Whatever the bundle says, the file it sends is not what the victim stored.
				c.blobs[own] = append([]byte("\x89PNG\r\n\x1a\n"), []byte("replaced by the bundle")...)
				tc.change(t, c, own, victim)
			})

			st := s.confirm(t, s.upload(t, crafted), inbound.ImportOptions{Mode: inbound.ImportVerbatim})
			require.Equal(t, "FAILED", st.State)
			assert.Equal(t, "IMPORT_INVALID", st.ErrorCode, st.ErrorMessage)
			assert.Nil(t, st.IncidentID)

			rc, err := s.blobs.Get(ctx(), victim)
			require.NoError(t, err, "the file of the other incident is still there")

			got, err := io.ReadAll(rc)
			require.NoError(t, err)
			require.NoError(t, rc.Close())

			assert.Equal(t, pngBytes, got, "and it was not replaced")
			assert.Equal(t, 1, s.blobs.count(), "nothing was stored for %s", srcID)
		})
	}
}

func TestImportService_ShiftedCopyMovesAllTimes(t *testing.T) {
	s := newImportStack(t, 0, nil)
	src, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy, Shift: inbound.ShiftToNow})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)

	srcEvents, copyEvents := contentEvents(s.eventsOf(t, src)), contentEvents(s.eventsOf(t, *st.IncidentID))
	newest := latestTime(copyEvents)

	assert.True(t, newest.Equal(testAt.Add(48*time.Hour)), "the newest entry moves to now, got %s", newest)

	// Intervals between events stay the same.
	first, last := srcEvents[0].OccurredAt, srcEvents[len(srcEvents)-1].OccurredAt
	assert.Equal(t, last.Sub(first), copyEvents[len(copyEvents)-1].OccurredAt.Sub(copyEvents[0].OccurredAt))
}

func latestTime(events []eventsourcing.Event) time.Time {
	latest := events[0].OccurredAt

	for _, e := range events {
		if e.OccurredAt.After(latest) {
			latest = e.OccurredAt
		}
	}

	return latest
}

func TestImportService_InterruptedImportIsInvisibleAndResumes(t *testing.T) {
	// The first write of events fails, as if the disk were full.
	s := newImportStack(t, 1, nil)
	_, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "FAILED", st.State)
	assert.Nil(t, st.IncidentID, "an unfinished import does not hand out its incident")

	target := hiddenIncident(t, s)

	acc, err := s.accesses.Load(ctx(), target)
	require.NoError(t, err, "the hidden access stream exists before any event")
	assert.Equal(t, access.Restricted, acc.Mode())
	assert.False(t, acc.HasAnyOwner(), "nobody can see an unfinished import")

	// Confirming again completes the same incident.
	_, err = s.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)
	s.imp.Wait()

	st, err = s.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	assert.Equal(t, target, *st.IncidentID)

	acc, err = s.accesses.Load(ctx(), target)
	require.NoError(t, err)
	assert.True(t, acc.IsOwner(testActor.Sub))

	events := contentEvents(s.eventsOf(t, target))
	seen := map[string]bool{}

	for _, e := range events {
		k := fmt.Sprintf("%s/%s/%d", e.StreamType, e.StreamID, e.Version)
		assert.False(t, seen[k], "no event is written twice")

		seen[k] = true
	}
}

// hiddenIncident finds the one incident whose access stream has no owner.
func hiddenIncident(t *testing.T, s *importStack) shared.IncidentID {
	t.Helper()

	var found []shared.IncidentID

	events, _, err := s.store.Read(ctx(), nil, 1000)
	require.NoError(t, err)

	for _, e := range events {
		if e.StreamType != "IncidentAccess" {
			continue
		}

		a, err := s.accesses.Load(ctx(), shared.IncidentID(e.StreamID))
		require.NoError(t, err)

		if !a.HasAnyOwner() {
			found = append(found, shared.IncidentID(e.StreamID))
		}
	}

	require.Len(t, found, 1)

	return found[0]
}

func TestImportService_TamperedBundleIsRefusedInThePreview(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)

	bad := bytes.Clone(data)
	bad[len(bad)/2] ^= 0xff

	id := s.upload(t, bad)

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.ErrorIs(t, err, shared.ErrImportInvalid)
}

type denyGlobal struct{}

func (denyGlobal) Can(context.Context, string, access.GlobalAction) (bool, error) { return false, nil }

func TestImportService_NeedsSystemAdmin(t *testing.T) {
	s := newImportStack(t, 0, denyGlobal{})

	_, err := s.imp.BeginImport(ctx(), testActor)
	require.ErrorIs(t, err, shared.ErrForbidden)
}

func TestImportService_UploadRulesAndOwnership(t *testing.T) {
	s := newImportStack(t, 0, nil)

	st, err := s.imp.BeginImport(ctx(), testActor)
	require.NoError(t, err)

	_, err = s.imp.AppendImportChunk(ctx(), st.ID, 5, bytes.NewReader([]byte("x")), testActor)
	require.Error(t, err, "a chunk must continue where the file ends")

	other := testActor
	other.Sub = "someone-else"
	_, err = s.imp.GetImportStatus(ctx(), st.ID, other)
	require.ErrorIs(t, err, shared.ErrNotFound, "another user's upload does not exist for you")

	require.NoError(t, s.imp.DiscardImport(ctx(), st.ID, testActor))
	_, err = s.imp.GetImportStatus(ctx(), st.ID, testActor)
	require.ErrorIs(t, err, shared.ErrNotFound)
}

func TestImportService_ShiftNeedsACopy(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)
	dst := newImportStack(t, 0, nil)
	_ = s
	id := dst.upload(t, data)

	_, err := dst.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)

	_, err = dst.imp.ConfirmImport(ctx(), id,
		inbound.ImportOptions{Mode: inbound.ImportVerbatim, Shift: inbound.ShiftToNow}, testActor)
	require.ErrorIs(t, err, shared.ErrInvalidInput)
}

// pngBytes starts with the PNG signature, so it is sniffed as an allowed image type.
var pngBytes = append([]byte("\x89PNG\r\n\x1a\n"), []byte("not really an image")...)

func TestImportService_AttachmentOfADisallowedTypeIsSkippedWithAWarning(t *testing.T) {
	s := newImportStack(t, 0, nil)

	id, _ := seedExportIncident(t, s.exp, []byte("plain text is not an allowed attachment"))

	var out bytes.Buffer

	_, err := s.exp.transfer.ExportIncident(ctx(), id, inbound.ExportOptions{WithAttachments: true}, &out, testActor)
	require.NoError(t, err)

	upload := s.upload(t, out.Bytes())
	st := s.confirm(t, upload, inbound.ImportOptions{Mode: inbound.ImportCopy})

	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	assert.Len(t, st.Warnings, 1)
	assert.Equal(t, 1, s.blobs.count(), "only the original file exists")
}

// fakeProgress reports the read models as caught up only once released.
type fakeProgress struct {
	released atomic.Bool
	cursors  atomic.Int32
}

func (f *fakeProgress) Applied(_ context.Context, cursor outbound.Cursor) (bool, error) {
	if len(cursor) > 0 {
		f.cursors.Add(1)
	}

	return f.released.Load(), nil
}

func TestImportService_WaitsForTheReadModelsAsAStepOfItsOwn(t *testing.T) {
	s := newImportStack(t, 0, nil)
	progress := &fakeProgress{}
	s.imp.WithProjectionProgress(progress, time.Millisecond, time.Minute)

	_, data := s.exported(t)
	id := s.upload(t, data)

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)
	_, err = s.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)

	// Everything is written, and the import says it is waiting, not done.
	require.Eventually(t, func() bool {
		st, err := s.imp.GetImportStatus(ctx(), id, testActor)

		return err == nil && st.State == "PROJECTING"
	}, 5*time.Second, time.Millisecond)

	st, err := s.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)
	assert.Nil(t, st.IncidentID, "the result is only handed out once the read models are ready")
	// The state is saved before the first poll, so the poll may not have happened yet.
	require.Eventually(t, func() bool {
		return progress.cursors.Load() > 0
	}, 5*time.Second, time.Millisecond, "it waits for the position of what it wrote")

	progress.released.Store(true)
	s.imp.Wait()

	st, err = s.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)
	assert.Equal(t, "DONE", st.State, st.ErrorMessage)
	assert.NotNil(t, st.IncidentID)
	assert.Empty(t, st.Warnings)
}

func TestImportService_FinishesWithANoteWhenTheReadModelsAreSlow(t *testing.T) {
	s := newImportStack(t, 0, nil)
	s.imp.WithProjectionProgress(&fakeProgress{}, time.Millisecond, 20*time.Millisecond)

	_, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})

	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	require.Len(t, st.Warnings, 1)
	assert.Contains(t, st.Warnings[0], "may take a moment")
}

// fakeDirectory answers key lookups from a table, like another server's /.well-known/jwks.json.
type fakeDirectory struct {
	keys map[string]string // instance|kid -> x
	err  error
	asks []string
}

func (f *fakeDirectory) PublicKey(_ context.Context, instance, keyID string) (string, error) {
	f.asks = append(f.asks, instance)

	if f.err != nil {
		return "", f.err
	}

	if x, ok := f.keys[instance+"|"+keyID]; ok {
		return x, nil
	}

	return "", outbound.ErrKeyNotFound
}

// signedStack exports with a signing key and imports into a second server.
type signedStack struct {
	src, dst *importStack
	keys     *service.InstanceKeyService
	info     inbound.InstanceKeyInfo
}

func newSignedStack(t *testing.T) *signedStack {
	t.Helper()

	keySvc := newKeyStack().service(t, "")
	info, err := keySvc.EnsureKey(ctx())
	require.NoError(t, err)

	src := newImportStack(t, 0, nil)
	src.exp.transfer.WithSigning(keySvc)

	dst := newImportStack(t, 0, nil)
	dst.imp.WithInstance("dest.example", "test")

	return &signedStack{src: src, dst: dst, keys: keySvc, info: info}
}

func (s *signedStack) export(t *testing.T) []byte {
	t.Helper()

	id, _ := seedExportIncident(t, s.src.exp, pngBytes)

	var out bytes.Buffer

	_, err := s.src.exp.transfer.ExportIncident(
		ctx(),
		id,
		inbound.ExportOptions{WithAttachments: true},
		&out,
		testActor,
	)
	require.NoError(t, err)

	return out.Bytes()
}

func (s *signedStack) preview(t *testing.T, data []byte) (inbound.ImportStatus, error) {
	t.Helper()

	return s.dst.imp.PreviewImport(ctx(), s.dst.upload(t, data), testActor)
}

func TestImportService_VerifiesTheSignatureWithTheKeyTheSourcePublishes(t *testing.T) {
	s := newSignedStack(t)
	dir := &fakeDirectory{keys: map[string]string{"srv-1|" + s.info.KeyID: s.info.X}}
	s.dst.imp.WithSignatureCheck(nil, dir)

	st, err := s.preview(t, s.export(t))
	require.NoError(t, err)

	assert.True(t, st.Preview.Signed)
	assert.Equal(t, "VERIFIED", st.Preview.Signature)
	assert.Equal(t, "srv-1", st.Preview.Signer)
	assert.Equal(t, s.info.KeyID, st.Preview.SignerKeyID)
	assert.Equal(t, []string{"srv-1"}, dir.asks, "it asked the server named in the bundle")
}

func TestImportService_AServerChecksItsOwnSignaturesWithoutTheNetwork(t *testing.T) {
	s := newSignedStack(t)
	dir := &fakeDirectory{err: errors.New("must not be asked")}
	s.dst.imp.WithInstance("srv-1", "test").WithSignatureCheck(s.keys, dir)

	st, err := s.preview(t, s.export(t))
	require.NoError(t, err)

	assert.Equal(t, "VERIFIED", st.Preview.Signature)
	assert.Empty(t, dir.asks)
}

func TestImportService_ASignatureItCannotCheckIsReportedNotRefused(t *testing.T) {
	s := newSignedStack(t)
	s.dst.imp.WithSignatureCheck(nil, &fakeDirectory{err: outbound.ErrKeyUnreachable})

	st, err := s.preview(t, s.export(t))
	require.NoError(t, err, "the bundle may be fine, its origin is just not established")

	assert.True(t, st.Preview.Signed)
	assert.Equal(t, "UNVERIFIABLE", st.Preview.Signature)
	assert.NotEmpty(t, st.Preview.SignatureReason)

	// And it can still be imported.
	_, err = s.dst.imp.ConfirmImport(ctx(), st.ID, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)
	s.dst.imp.Wait()
}

func TestImportService_NoDirectoryMeansUnverifiable(t *testing.T) {
	s := newSignedStack(t)

	st, err := s.preview(t, s.export(t))
	require.NoError(t, err)

	assert.Equal(t, "UNVERIFIABLE", st.Preview.Signature)
}

func TestImportService_RefusesASignatureThatDoesNotMatchTheKeyThePublisherNames(t *testing.T) {
	s := newSignedStack(t)

	// The source publishes some other key under the ID the bundle names.
	other := newKeyStack().service(t, "")
	otherInfo, err := other.EnsureKey(ctx())
	require.NoError(t, err)

	s.dst.imp.WithSignatureCheck(nil, &fakeDirectory{keys: map[string]string{"srv-1|" + s.info.KeyID: otherInfo.X}})

	_, err = s.preview(t, s.export(t))
	require.ErrorIs(t, err, shared.ErrImportInvalid)
}

func TestImportService_AnUnsignedBundleHasNoSignature(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)

	st, err := s.imp.PreviewImport(ctx(), s.upload(t, data), testActor)
	require.NoError(t, err)

	assert.False(t, st.Preview.Signed)
	assert.Equal(t, "NONE", st.Preview.Signature)
}

// previewThenConfirm previews a signed bundle and starts the import, returning the final status.
func (s *signedStack) previewThenConfirm(t *testing.T, data []byte, between func(id uuid.UUID)) inbound.ImportStatus {
	t.Helper()

	id := s.dst.upload(t, data)

	_, err := s.dst.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)

	if between != nil {
		between(id)
	}

	_, err = s.dst.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)
	s.dst.imp.Wait()

	st, err := s.dst.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)

	return st
}

// nothingWritten asserts that the import left no trace in the event store.
func nothingWritten(t *testing.T, s *importStack) {
	t.Helper()

	events, _, err := s.store.Read(ctx(), nil, 1000)
	require.NoError(t, err)

	for _, e := range events {
		assert.NotEqual(t, "IncidentAccess", e.StreamType, "the job wrote before it had verified the file")
	}
}

func TestImportService_ChecksTheSignatureAgainBeforeWriting(t *testing.T) {
	published := func(s *signedStack) *fakeDirectory {
		return &fakeDirectory{keys: map[string]string{"srv-1|" + s.info.KeyID: s.info.X}}
	}

	t.Run("a signature that still verifies is imported", func(t *testing.T) {
		s := newSignedStack(t)
		s.dst.imp.WithSignatureCheck(nil, published(s))

		st := s.previewThenConfirm(t, s.export(t), nil)

		assert.Equal(t, "DONE", st.State, st.ErrorMessage)
	})

	t.Run("a key that can no longer be found fails the import before it writes", func(t *testing.T) {
		s := newSignedStack(t)
		dir := published(s)
		s.dst.imp.WithSignatureCheck(nil, dir)

		st := s.previewThenConfirm(t, s.export(t), func(uuid.UUID) { dir.err = outbound.ErrKeyUnreachable })

		assert.Equal(t, "FAILED", st.State)
		assert.Equal(t, "IMPORT_INVALID", st.ErrorCode)
		assert.Contains(t, st.ErrorMessage, "verified at the preview")
		nothingWritten(t, s.dst)
	})

	t.Run("a signature that no longer matches fails the import", func(t *testing.T) {
		s := newSignedStack(t)
		dir := published(s)
		s.dst.imp.WithSignatureCheck(nil, dir)

		other := newKeyStack().service(t, "")
		otherInfo, err := other.EnsureKey(ctx())
		require.NoError(t, err)

		st := s.previewThenConfirm(t, s.export(t), func(uuid.UUID) {
			dir.keys = map[string]string{"srv-1|" + s.info.KeyID: otherInfo.X}
		})

		assert.Equal(t, "FAILED", st.State)
		assert.Equal(t, "IMPORT_INVALID", st.ErrorCode)
		nothingWritten(t, s.dst)
	})

	t.Run("a file that was swapped after the preview fails the import", func(t *testing.T) {
		s := newSignedStack(t)
		s.dst.imp.WithSignatureCheck(nil, published(s))

		previewed := s.export(t)
		swapped := s.export(t) // another incident, signed by the same server

		st := s.previewThenConfirm(t, previewed, func(id uuid.UUID) {
			require.NoError(t, os.WriteFile(filepath.Join(s.dst.dir, id.String()+".bundle"), swapped, 0o600))
		})

		assert.Equal(t, "FAILED", st.State)
		assert.Equal(t, "IMPORT_INVALID", st.ErrorCode)
		assert.Contains(t, st.ErrorMessage, "not the one that was previewed")
		nothingWritten(t, s.dst)
	})

	t.Run("a signature that could not be checked at the preview is still accepted", func(t *testing.T) {
		s := newSignedStack(t) // no directory: unverifiable, and shown as such

		st := s.previewThenConfirm(t, s.export(t), nil)

		assert.Equal(t, "DONE", st.State, st.ErrorMessage)
	})
}

func TestImportService_WholeDaysMoveByExactDaysAndNeverPastTheTarget(t *testing.T) {
	s := newImportStack(t, 0, nil)
	src, data := s.exported(t)
	id := s.upload(t, data)

	// The entries are at the test time. 47 hours later is one whole day and 23 hours: one day.
	to := testAt.Add(47 * time.Hour)
	st := s.confirm(t, id, inbound.ImportOptions{
		Mode: inbound.ImportCopy, Shift: inbound.ShiftToTime, ShiftTo: &to, WholeDays: true,
	})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)

	srcEvents, copyEvents := contentEvents(s.eventsOf(t, src)), contentEvents(s.eventsOf(t, *st.IncidentID))
	require.Len(t, copyEvents, len(srcEvents))

	for i := range srcEvents {
		assert.Equal(
			t,
			srcEvents[i].OccurredAt.Add(24*time.Hour),
			copyEvents[i].OccurredAt,
			"event %d moved by exactly a day",
			i,
		)
	}

	newest := latestTime(copyEvents)
	assert.False(t, newest.After(to), "the newest entry is not after the time it was moved to")
}

// stepClock is a clock a test moves by hand.
type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.t
}

func (c *stepClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.t = c.t.Add(d)
}

// runningManifest puts an import that is "running" on disk, as another pod would have left it.
func runningManifest(t *testing.T, s *importStack, owner string, lastSign time.Time) uuid.UUID {
	t.Helper()

	id := uuid.New()
	require.NoError(t, s.staging.Create(ctx(), outbound.ImportManifest{
		ID: id, Owner: owner, State: outbound.ImportImporting, CreatedAt: lastSign, UpdatedAt: lastSign,
	}))

	// Create writes the manifest as given; put the state and the time back in case it normalizes.
	m, err := s.staging.Load(ctx(), id)
	require.NoError(t, err)

	m.State, m.UpdatedAt = outbound.ImportImporting, lastSign
	require.NoError(t, s.staging.Save(ctx(), m))

	return id
}

func TestImportService_OnlyAnImportThatStoppedGivingSignsOfLifeIsMarkedInterrupted(t *testing.T) {
	clock := &stepClock{t: testAt}
	importClockOverride = clock

	t.Cleanup(func() { importClockOverride = nil })

	s := newImportStack(t, 0, nil)

	// Two imports that no job of this pod runs: one another pod ran a moment ago, one that went quiet.
	alive := runningManifest(t, s, "alice", clock.Now().Add(-5*time.Second))
	gone := runningManifest(t, s, "alice", clock.Now().Add(-10*time.Minute))

	require.NoError(t, s.imp.Recover(ctx(), 24*time.Hour))

	stateOf := func(id uuid.UUID) outbound.ImportState {
		m, err := s.staging.Load(ctx(), id)
		require.NoError(t, err)

		return m.State
	}

	assert.Equal(t, outbound.ImportImporting, stateOf(alive), "another pod's running import is left alone")
	assert.Equal(
		t,
		outbound.ImportInterrupted,
		stateOf(gone),
		"one that went quiet is interrupted, and can be continued",
	)

	// Time passes without a sign of life from the first: now it counts as stopped too.
	clock.advance(5 * time.Minute)
	require.NoError(t, s.imp.Recover(ctx(), 24*time.Hour))
	assert.Equal(t, outbound.ImportInterrupted, stateOf(alive))
}

func TestImportService_ARunningImportKeepsSayingItIsAlive(t *testing.T) {
	clock := &stepClock{t: testAt}
	importClockOverride = clock

	t.Cleanup(func() { importClockOverride = nil })

	s := newImportStack(t, 0, nil)
	s.imp.WithHeartbeat(5 * time.Millisecond)

	// The read models never catch up, so the job stays in its last step for as long as the test wants.
	progress := &fakeProgress{}
	s.imp.WithProjectionProgress(progress, time.Millisecond, time.Minute)

	_, data := s.exported(t)
	id := s.upload(t, data)

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)
	_, err = s.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		st, err := s.imp.GetImportStatus(ctx(), id, testActor)

		return err == nil && st.State == "PROJECTING"
	}, 5*time.Second, time.Millisecond)

	updated := func() time.Time {
		m, err := s.staging.Load(ctx(), id)
		require.NoError(t, err)

		return m.UpdatedAt
	}

	// Time moves on; the job, which is only waiting, still refreshes its manifest.
	before := updated()

	clock.advance(time.Minute)
	require.Eventually(t, func() bool { return updated().After(before) }, 5*time.Second, 5*time.Millisecond,
		"the heartbeat refreshes the manifest while the job waits")

	// So a sweep by another pod does not take it for cut off.
	require.NoError(t, s.imp.Recover(ctx(), 24*time.Hour))

	st, err := s.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)
	assert.Equal(t, "PROJECTING", st.State)

	progress.released.Store(true)
	s.imp.Wait()
}

// scanFinder finds unfinished imports the way the database adapters do, from the audit streams, by
// reading every event of the in-memory store.
type scanFinder struct{ store *inmem.EventStore }

func (f scanFinder) UnfinishedImports(
	ctx context.Context, startedBefore time.Time, limit int,
) ([]outbound.UnfinishedImport, error) {
	events, _, err := f.store.Read(ctx, nil, 100000)
	if err != nil {
		return nil, err
	}

	type seen struct {
		started    eventsourcing.Event
		finished   bool
		discarded  bool
		importID   string
		incidentID shared.IncidentID
	}

	streams := map[uuid.UUID]*seen{}

	for _, e := range events {
		if e.StreamType != "IncidentTransfer" {
			continue
		}

		if streams[e.StreamID] == nil {
			streams[e.StreamID] = &seen{}
		}

		st := streams[e.StreamID]

		switch e.EventType {
		case "ImportStarted":
			var d struct {
				IncidentID shared.IncidentID `json:"incidentId"`
				ImportID   string            `json:"importId"`
			}

			raw, _ := e.Data.(jsontext.Value)
			if err := json.Unmarshal(raw, &d); err != nil {
				return nil, err
			}

			st.started, st.importID, st.incidentID = e, d.ImportID, d.IncidentID
		case "ImportedFrom":
			st.finished = true
		case "ImportDiscarded":
			st.discarded = true
		}
	}

	var out []outbound.UnfinishedImport

	for _, st := range streams {
		if st.importID == "" || st.finished {
			continue
		}

		old := !startedBefore.IsZero() && !st.started.RecordedAt.After(startedBefore)
		if old || st.discarded {
			out = append(
				out,
				outbound.UnfinishedImport{IncidentID: st.incidentID, ImportID: st.importID, Discarded: st.discarded},
			)
		}
	}

	if len(out) > limit {
		out = out[:limit]
	}

	return out, nil
}

// retentionFor builds the retention service with the unfinished-imports cleanup of an import stack.
func retentionFor(
	s *importStack,
	store *retentionStore,
	now time.Time,
	maxAge time.Duration,
) *service.RetentionService {
	return service.NewRetentionService(
		inmem.NewTransactor(), s.incRepo, store, fixedClock{t: now}, inmem.NewNotifier(),
	).WithUnfinishedImports(scanFinder{store: s.store}, maxAge, s.imp)
}

// failedImport leaves an import that failed on its first write: a hidden incident and a manifest.
func failedImport(t *testing.T) (*importStack, uuid.UUID, shared.IncidentID) {
	t.Helper()

	s := newImportStack(t, 1, nil)
	_, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "FAILED", st.State)

	return s, id, hiddenIncident(t, s)
}

func TestImportService_ADiscardedImportLeavesItsIncidentToRetentionToRemove(t *testing.T) {
	s, id, hidden := failedImport(t)

	require.NoError(t, s.imp.DiscardImport(ctx(), id, testActor))

	_, err := s.staging.Load(ctx(), id)
	require.ErrorIs(t, err, shared.ErrNotFound, "the staged file and the manifest are gone at once")

	// The incident is removed by retention, which also runs for nothing else here.
	archive := &retentionStore{}
	result, err := retentionFor(s, archive, time.Now().Add(48*time.Hour), 7*24*time.Hour).Run(ctx(), 0, 0)
	require.NoError(t, err)

	assert.Equal(t, 1, result.Archived, "counts as an archive, so the read models are rebuilt")
	assert.Equal(t, []shared.IncidentID{hidden}, archive.archived)
}

func TestImportService_AForgottenUnfinishedImportIsRemovedAfterTheConfiguredTime(t *testing.T) {
	s, id, hidden := failedImport(t)
	week := 7 * 24 * time.Hour
	// The in-memory store stamps events with the real time.
	started := time.Now()

	t.Run("not yet: somebody may still continue it", func(t *testing.T) {
		archive := &retentionStore{}
		result, err := retentionFor(s, archive, started.Add(week-time.Hour), week).Run(ctx(), 0, 0)
		require.NoError(t, err)

		assert.Zero(t, result.Archived)
		assert.Empty(t, archive.archived)

		_, err = s.staging.Load(ctx(), id)
		require.NoError(t, err, "its manifest is still there to continue it")
	})

	t.Run("when it has been forgotten", func(t *testing.T) {
		archive := &retentionStore{}
		result, err := retentionFor(s, archive, started.Add(week+time.Hour), week).Run(ctx(), 0, 0)
		require.NoError(t, err)

		assert.Equal(t, 1, result.Archived)
		assert.Equal(t, []shared.IncidentID{hidden}, archive.archived)

		_, err = s.staging.Load(ctx(), id)
		require.ErrorIs(t, err, shared.ErrNotFound, "and so are its staged file and manifest")
	})
}

func TestImportService_NoAgeLimitRemovesOnlyDiscardedImports(t *testing.T) {
	s, _, _ := failedImport(t)

	archive := &retentionStore{}
	result, err := retentionFor(s, archive, time.Now().Add(365*24*time.Hour), 0).Run(ctx(), 0, 0)
	require.NoError(t, err)

	assert.Zero(t, result.Archived, "an unfinished import that nobody discarded stays")
}

func TestImportService_AFinishedImportIsNeverRemoved(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)

	archive := &retentionStore{}
	result, err := retentionFor(s, archive, time.Now().Add(10*365*24*time.Hour), time.Hour).Run(ctx(), 0, 0)
	require.NoError(t, err)

	assert.Zero(t, result.Archived)
	assert.Empty(t, archive.archived)
}

func TestImportService_ARunningImportIsNotDiscarded(t *testing.T) {
	clock := &stepClock{t: testAt}
	importClockOverride = clock

	t.Cleanup(func() { importClockOverride = nil })

	s := newImportStack(t, 0, nil)
	progress := &fakeProgress{}
	s.imp.WithProjectionProgress(progress, time.Millisecond, time.Minute)

	_, data := s.exported(t)
	id := s.upload(t, data)

	_, err := s.imp.PreviewImport(ctx(), id, testActor)
	require.NoError(t, err)
	_, err = s.imp.ConfirmImport(ctx(), id, inbound.ImportOptions{Mode: inbound.ImportCopy}, testActor)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		st, err := s.imp.GetImportStatus(ctx(), id, testActor)

		return err == nil && st.State == "PROJECTING"
	}, 5*time.Second, time.Millisecond)

	require.ErrorIs(t, s.imp.DiscardImport(ctx(), id, testActor), shared.ErrConflict)

	progress.released.Store(true)
	s.imp.Wait()
}

// staleFinder lists an import as unfinished, as a list read a moment before the import finished would.
type staleFinder struct{ candidate outbound.UnfinishedImport }

func (f staleFinder) UnfinishedImports(context.Context, time.Time, int) ([]outbound.UnfinishedImport, error) {
	return []outbound.UnfinishedImport{f.candidate}, nil
}

func TestImportService_AnImportThatFinishedAfterTheListWasReadIsNotRemoved(t *testing.T) {
	s := newImportStack(t, 0, nil)
	_, data := s.exported(t)
	id := s.upload(t, data)

	st := s.confirm(t, id, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	require.NotNil(t, st.IncidentID)

	archive := &retentionStore{}
	retention := service.NewRetentionService(
		inmem.NewTransactor(),
		s.incRepo,
		archive,
		fixedClock{t: time.Now().Add(365 * 24 * time.Hour)},
		inmem.NewNotifier(),
	).WithUnfinishedImports(
		staleFinder{outbound.UnfinishedImport{IncidentID: *st.IncidentID, ImportID: id.String(), Discarded: true}},
		time.Hour, s.imp,
	)

	result, err := retention.Run(ctx(), 0, 0)
	require.NoError(t, err)

	assert.Zero(t, result.Archived)
	assert.Empty(t, archive.archived, "it finished, so there is nothing left to clean up")
}

func TestImportService_AnOldImportThatWasContinuedIsNotAbandoned(t *testing.T) {
	s, id, _ := failedImport(t)

	// Somebody continued it: the manifest says it is working and has just given a sign of life.
	m, err := s.staging.Load(ctx(), id)
	require.NoError(t, err)

	m.State = outbound.ImportImporting
	m.UpdatedAt = testAt.Add(48 * time.Hour)
	require.NoError(t, s.staging.Save(ctx(), m))

	archive := &retentionStore{}
	result, err := retentionFor(s, archive, time.Now().Add(30*24*time.Hour), 7*24*time.Hour).Run(ctx(), 0, 0)
	require.NoError(t, err)

	assert.Zero(t, result.Archived, "an old start time alone does not make an import abandoned")
	assert.Empty(t, archive.archived)
}

func TestImportService_StatusSaysWhetherTheIncidentIsComplete(t *testing.T) {
	failed, id, _ := failedImport(t)

	st, err := failed.imp.GetImportStatus(ctx(), id, testActor)
	require.NoError(t, err)
	assert.False(t, st.Finalized, "an import that failed while writing left a partial incident")

	done := newImportStack(t, 0, nil)
	_, data := done.exported(t)
	doneID := done.upload(t, data)

	st = done.confirm(t, doneID, inbound.ImportOptions{Mode: inbound.ImportCopy})
	require.Equal(t, "DONE", st.State, st.ErrorMessage)
	assert.True(t, st.Finalized)
}
