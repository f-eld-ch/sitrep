package service_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/bundle"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

type denyChecker struct{}

func (denyChecker) Can(context.Context, string, shared.IncidentID, access.Action) (bool, error) {
	return false, nil
}

type exportStack struct {
	store     *inmem.EventStore
	blobs     *memBlobStore
	incidents inbound.IncidentService
	messages  inbound.MessageService
	transfer  *service.TransferService
}

func newExportStack(t *testing.T, withBlobs bool, checker outbound.IncidentAccessChecker) *exportStack {
	t.Helper()

	store := inmem.NewEventStore()
	blobs := newMemBlobStore(0)

	opts := []service.FactoryOption{
		service.WithTransactor(inmem.NewTransactor()),
		service.WithClock(fixedClock{t: testAt}),
		service.WithIDs(inmem.UUIDGen{}),
		service.WithNotifier(inmem.NewNotifier()),
		service.WithMessageCounter(inmem.NewMessageCounter()),
		service.WithIncidentHierarchyGuard(inmem.NewIncidentHierarchyGuard(store)),
	}
	if withBlobs {
		opts = append(opts, service.WithBlobStore(blobs))
	}

	if checker != nil {
		opts = append(opts, service.WithIncidentAccessChecker(checker))
	}

	factory := service.NewFactory(opts...)
	incidents := eventstore.NewIncidentRepository(store)
	messages := eventstore.NewMessageRepository(store)
	layers := eventstore.NewLayerRepository(store)

	return &exportStack{
		store:     store,
		blobs:     blobs,
		incidents: factory.IncidentService(incidents, layers),
		messages:  factory.MessageService(messages, incidents),
		transfer: factory.TransferService(
			store, bundle.Codec{}, incidents, eventstore.NewIncidentTransferRepository(store), "srv-1", "test",
		),
	}
}

type collector struct {
	header outbound.BundleHeader
	events []eventsourcing.Event
	blobs  map[string][]byte
}

func (c *collector) Header(h outbound.BundleHeader) error { c.header = h; return nil }

func (c *collector) Events(e []eventsourcing.Event) error {
	c.events = append(c.events, e...)

	return nil
}

func (c *collector) Blob(b outbound.BundleBlob, r io.Reader) error {
	data, err := io.ReadAll(r)
	c.blobs[b.StorageKey] = data

	return err
}

func (c *collector) Trailer(outbound.BundleTrailer) error { return nil }

func readBundle(t *testing.T, data []byte) *collector {
	t.Helper()

	c := &collector{blobs: map[string][]byte{}}
	require.NoError(t, bundle.Codec{}.NewReader(bytes.NewReader(data), outbound.DefaultBundleLimits()).Read(c))

	return c
}

func seedExportIncident(t *testing.T, s *exportStack, content []byte) (shared.IncidentID, string) {
	t.Helper()

	inc, err := s.incidents.CreateIncident(ctx(), "Übung", nil, nil, nil, testActor)
	require.NoError(t, err)

	msg, err := s.messages.RecordMessage(ctx(), inc.IncidentID,
		"Status", "A", "", "B", "", shared.MediumRadio, nil, testActor)
	require.NoError(t, err)

	att, err := s.messages.AttachFile(ctx(), msg.ID, fileInput("a.txt", "text/plain", content), testActor)
	require.NoError(t, err)

	return inc.IncidentID, att.StorageKey
}

func TestTransferService_ExportIncident(t *testing.T) {
	t.Run("writes the incident with its attachments and records the export", func(t *testing.T) {
		s := newExportStack(t, true, nil)
		content := []byte("hello attachment")
		id, key := seedExportIncident(t, s, content)

		var out bytes.Buffer

		res, err := s.transfer.ExportIncident(ctx(), id, inbound.ExportOptions{WithAttachments: true}, &out, testActor)
		require.NoError(t, err)
		assert.Equal(t, 1, res.Blobs)
		assert.Zero(t, res.MissingBlobs)

		got := readBundle(t, out.Bytes())
		assert.Equal(t, uuid.UUID(id), got.header.IncidentID)
		assert.Equal(t, "srv-1", got.header.SourceInstanceID)
		assert.True(t, got.header.IncludesAttachments)
		assert.Equal(t, content, got.blobs[key])
		assert.Equal(t, res.Events, int64(len(got.events)))

		types := map[string]bool{}
		for _, e := range got.events {
			types[e.StreamType] = true
		}

		assert.True(t, types["Incident"] && types["Message"])
		assert.False(t, types["IncidentTransfer"], "the audit stream stays on this server")
		assert.False(t, types["IncidentAccess"], "access decisions stay on this server")

		audit, err := eventstore.NewIncidentTransferRepository(s.store).Load(ctx(), id)
		require.NoError(t, err)
		assert.Equal(t, 1, audit.Exports())
		assert.Equal(t, transfer.StreamID(id), audit.Root().ID())
	})

	t.Run("without attachments leaves the files out", func(t *testing.T) {
		s := newExportStack(t, true, nil)
		id, _ := seedExportIncident(t, s, []byte("x"))

		var out bytes.Buffer

		res, err := s.transfer.ExportIncident(ctx(), id, inbound.ExportOptions{}, &out, testActor)
		require.NoError(t, err)
		assert.Zero(t, res.Blobs)
		assert.Empty(t, readBundle(t, out.Bytes()).blobs)
	})

	t.Run("counts attachments whose file is gone", func(t *testing.T) {
		s := newExportStack(t, true, nil)
		id, key := seedExportIncident(t, s, []byte("x"))
		require.NoError(t, s.blobs.Delete(ctx(), key))

		res, err := s.transfer.ExportIncident(ctx(), id,
			inbound.ExportOptions{WithAttachments: true}, io.Discard, testActor)
		require.NoError(t, err)
		assert.Equal(t, 1, res.MissingBlobs)
	})

	t.Run("refuses without export permission and writes nothing", func(t *testing.T) {
		s := newExportStack(t, true, denyChecker{})

		var out bytes.Buffer

		_, err := s.transfer.ExportIncident(
			ctx(),
			shared.IncidentID(uuid.New()),
			inbound.ExportOptions{},
			&out,
			testActor,
		)
		require.ErrorIs(t, err, shared.ErrForbidden)
		assert.Zero(t, out.Len())
	})

	t.Run("unknown incident is not found before anything is written", func(t *testing.T) {
		s := newExportStack(t, true, nil)

		var out bytes.Buffer

		_, err := s.transfer.ExportIncident(
			ctx(),
			shared.IncidentID(uuid.New()),
			inbound.ExportOptions{},
			&out,
			testActor,
		)
		require.ErrorIs(t, err, shared.ErrNotFound)
		assert.Zero(t, out.Len())
	})

	t.Run("attachments need a blob store", func(t *testing.T) {
		s := newExportStack(t, false, nil)

		_, err := s.transfer.ExportIncident(ctx(), shared.IncidentID(uuid.New()),
			inbound.ExportOptions{WithAttachments: true}, io.Discard, testActor)
		require.ErrorIs(t, err, shared.ErrNotSupported)
	})
}
