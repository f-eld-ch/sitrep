package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"mime"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/transform"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// runImport is the background job of a confirmed import. It records its result in the manifest.
func (s *ImportService) runImport(ctx context.Context, id uuid.UUID, actor identity.Actor) {
	ctx, span := s.tracer.Start(ctx, "ImportService.runImport")
	defer span.End()

	m, err := s.staging.Load(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "import: manifest lost", slog.String("import_id", id.String()),
			slog.String("error", err.Error()))

		return
	}

	slog.InfoContext(ctx, "importing incident bundle",
		slog.String("import_id", id.String()),
		slog.String("incident_id", m.IncidentID.String()),
		slog.String("mode", m.Mode),
		slog.String("source_instance", sourceInstanceOf(m)),
		slog.Int64("events", totalEventsOf(m)),
		slog.Int64("already_written", m.ProcessedEvents),
		slog.String("actor", actor.Sub))

	// While the job runs it says so regularly, for the other pods that may share the staging directory.
	beatCtx, stopBeat := context.WithCancel(ctx)
	defer stopBeat()

	go func() {
		ticker := time.NewTicker(s.heartbeat)
		defer ticker.Stop()

		for {
			select {
			case <-beatCtx.Done():
				return
			case <-ticker.C:
				s.beat(beatCtx, id)
			}
		}
	}()

	err = s.execute(ctx, &m, actor)

	stopBeat()

	switch {
	case err == nil:
		m.State = outbound.ImportDone
		m.ErrorCode, m.ErrorMessage = "", ""

		slog.InfoContext(ctx, "incident bundle imported",
			slog.String("import_id", id.String()),
			slog.String("incident_id", m.IncidentID.String()),
			slog.Int("warnings", len(m.Warnings)))
	case errors.Is(err, context.Canceled):
		m.State = outbound.ImportInterrupted
		m.ErrorCode, m.ErrorMessage = "IMPORT_INTERRUPTED", "the server stopped while importing"
	default:
		m.State = outbound.ImportFailed
		m.ErrorCode, m.ErrorMessage = importErrorCode(err), err.Error()

		span.RecordError(err)
		recordSpanError(span, err)
		logIfUnexpected(ctx, "ImportIncident", err, slog.String("import_id", id.String()))
	}

	// The final write must survive a cancelled context, or a stopped server forgets the outcome.
	if err := s.save(context.WithoutCancel(ctx), &m); err != nil {
		slog.ErrorContext(ctx, "import: could not save the outcome", slog.String("import_id", id.String()),
			slog.String("error", err.Error()))

		return
	}

	if m.State == outbound.ImportDone {
		_ = s.staging.RemoveFile(ctx, id)
		_ = s.notifier.Notify(ctx)
	}
}

func sourceInstanceOf(m outbound.ImportManifest) string {
	if m.Preview == nil {
		return ""
	}

	return m.Preview.SourceInstance
}

func totalEventsOf(m outbound.ImportManifest) int64 {
	if m.Preview == nil {
		return 0
	}

	return m.Preview.Events
}

func importErrorCode(err error) string {
	switch {
	case errors.Is(err, shared.ErrImportUnsupported), errors.Is(err, outbound.ErrBundleUnsupported):
		return "IMPORT_UNSUPPORTED"
	case errors.Is(err, shared.ErrImportInvalid), errors.Is(err, outbound.ErrBundleInvalid),
		errors.Is(err, outbound.ErrBundleTooLarge):
		return "IMPORT_INVALID"
	case errors.Is(err, shared.ErrImportExists), errors.Is(err, shared.ErrConflict):
		return "IMPORT_EXISTS"
	default:
		return "INTERNAL_ERROR"
	}
}

func (s *ImportService) execute(ctx context.Context, m *outbound.ImportManifest, actor identity.Actor) error {
	// Before anything is written: the signature is checked again, not taken from the preview.
	if err := s.verifyStaged(ctx, *m); err != nil {
		return err
	}

	f, err := s.staging.Open(ctx, m.ID)
	if err != nil {
		return err
	}

	defer func() { _ = f.Close() }()

	h := &importHandler{
		s: s, m: m, actor: actor, target: shared.IncidentID(m.IncidentID), ctx: ctx,
		attachmentKeys: map[string]struct{}{},
	}

	if err := s.codec.NewReader(f, s.bundleLimits()).Read(h); err != nil {
		return mapBundleError(err)
	}

	if err := h.finalize(ctx); err != nil {
		return err
	}

	// From here on the incident is complete; a failure while waiting for the read models does not
	// make it partial again.
	m.Finalized = true

	return s.awaitProjection(ctx, m)
}

type streamKey struct {
	streamType string
	id         uuid.UUID
}

// importHandler receives the verified items of a bundle and writes them to the store.
type importHandler struct {
	s      *ImportService
	m      *outbound.ImportManifest
	actor  identity.Actor
	target shared.IncidentID

	ctx       context.Context //nolint:containedctx // the reader's callbacks carry no context
	header    outbound.BundleHeader
	rekey     *transform.Rekeyer
	retime    *transform.Retimer
	existing  map[streamKey][]eventsourcing.Hash
	maxNumber int
	// attachmentKeys are the storage keys of the attachments that the events of a verbatim import add;
	// only the files under these keys are stored.
	attachmentKeys map[string]struct{}
	// last is the position of the last event this run wrote.
	last    outbound.Cursor
	skipped int
}

// context returns the context of the running job; the reader's callbacks carry none.
func (h *importHandler) context() context.Context {
	if h.ctx == nil {
		return h.s.baseCtx
	}

	return h.ctx
}

func (h *importHandler) Header(hdr outbound.BundleHeader) error {
	h.header = hdr

	if hdr.IncidentID != h.m.Preview.SourceIncidentID {
		return fmt.Errorf("%w: the bundle changed after the preview", shared.ErrImportInvalid)
	}

	if h.m.Mode == string(inbound.ImportCopy) {
		h.rekey = transform.NewRekeyer(shared.IncidentID(hdr.IncidentID), h.target)
	}

	if shift := h.s.shiftFunc(*h.m); shift != nil {
		h.retime = transform.NewRetimer(shift)
	}

	if err := h.ensureHiddenAccess(); err != nil {
		return err
	}

	return h.loadExisting()
}

// ensureHiddenAccess creates the access stream that keeps the incident invisible, before any
// of its events exist. Without it a partial import would show up in lists.
func (h *importHandler) ensureHiddenAccess() error {
	ctx := h.context()

	return h.s.tx.WithinTx(ctx, func(ctx context.Context) error {
		at := h.s.clock.Now()

		_, err := h.s.accessRepo.Load(ctx, h.target)
		if errors.Is(err, shared.ErrNotFound) {
			a := access.NewIncidentAccess(h.target)
			if err := a.InitializeHidden(h.actor.Sub, at); err != nil {
				return err
			}

			if _, err := h.s.accessRepo.Save(ctx, a); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// Recorded together with the hidden incident, and until the import finishes it marks what the
		// incident is: the leftover of an unfinished import, which can be found and removed.
		t, err := h.s.transfers.Load(ctx, h.target)
		if errors.Is(err, shared.ErrNotFound) {
			t, err = transfer.New(h.target), nil
		}

		if err != nil {
			return err
		}

		if err := t.RecordImportStarted(transfer.ImportStarted{
			ImportID:         h.m.ID.String(),
			SourceInstance:   h.header.SourceInstanceID,
			SourceIncidentID: shared.IncidentID(h.header.IncidentID),
			Mode:             transfer.Mode(h.m.Mode),
		}, h.actor.Sub, at); err != nil {
			return err
		}

		if len(t.Root().PendingEvents()) == 0 {
			return nil
		}

		_, err = h.s.transfers.Save(ctx, t)

		return err
	})
}

// loadExisting reads what an earlier, interrupted run already wrote.
func (h *importHandler) loadExisting() error {
	h.existing = map[streamKey][]eventsourcing.Hash{}

	var cursor outbound.Cursor

	for {
		batch, next, err := h.s.events.ReadIncident(h.context(), uuid.UUID(h.target), cursor, exportBatchSize)
		if err != nil {
			return err
		}

		if len(batch) == 0 {
			return nil
		}

		cursor = next

		for _, e := range batch {
			if !eventcatalog.Transferable(e.StreamType) {
				continue
			}

			hash, err := eventsourcing.CanonicalHash(e)
			if err != nil {
				return err
			}

			k := streamKey{e.StreamType, e.StreamID}
			h.existing[k] = append(h.existing[k], hash)
		}
	}
}

func (h *importHandler) transform(e eventsourcing.Event) (eventsourcing.Event, error) {
	var err error

	if h.rekey != nil {
		if e, err = h.rekey.Event(e); err != nil {
			return e, fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
		}
	}

	if h.retime != nil {
		if e, err = h.retime.Event(e); err != nil {
			return e, fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
		}
	}

	return e, nil
}

func (h *importHandler) origin() map[string]any {
	return map[string]any{
		"kind":           "import",
		"bundle":         h.m.ID.String(),
		"sourceInstance": h.header.SourceInstanceID,
		"mode":           h.m.Mode,
		"shiftSeconds":   h.m.ShiftSeconds,
		"at":             h.s.clock.Now().UTC().Format(time.RFC3339),
	}
}

func (h *importHandler) Events(events []eventsourcing.Event) error {
	ctx := h.context()
	toAppend := make([]eventsourcing.Event, 0, len(events))

	for _, src := range events {
		if !eventcatalog.Transferable(src.StreamType) {
			return fmt.Errorf("%w: stream type %s is not transferable", shared.ErrImportInvalid, src.StreamType)
		}

		e, err := h.transform(src)
		if err != nil {
			return err
		}

		meta := maps.Clone(e.Metadata)
		if meta == nil {
			meta = map[string]any{}
		}

		meta[eventsourcing.OriginMetadataKey] = h.origin()
		e.Metadata = meta

		if err := h.trackNumber(e); err != nil {
			return err
		}

		if err := h.trackAttachment(e); err != nil {
			return err
		}

		key := streamKey{e.StreamType, e.StreamID}
		have := h.existing[key]

		if e.Version <= len(have) {
			hash, err := eventsourcing.CanonicalHash(e)
			if err != nil {
				return err
			}

			if hash != have[e.Version-1] {
				return fmt.Errorf("%w: %s %s v%d differs from what an earlier import wrote",
					shared.ErrImportExists, e.StreamType, e.StreamID, e.Version)
			}

			continue
		}

		hash, err := eventsourcing.CanonicalHash(e)
		if err != nil {
			return err
		}

		h.existing[key] = append(have, hash)
		toAppend = append(toAppend, e)
	}

	if len(toAppend) > 0 {
		err := h.s.tx.WithinTx(ctx, func(ctx context.Context) error {
			c, err := h.s.events.AppendReplicated(ctx, uuid.UUID(h.target), toAppend)
			if err == nil {
				h.note(c)
			}

			return err
		})
		if err != nil {
			return err
		}
	}

	h.m.ProcessedEvents += int64(len(events))
	h.m.LastCursor = h.last

	return h.s.save(ctx, h.m)
}

// trackNumber remembers the highest message number, to seed the counter at the end.
func (h *importHandler) trackNumber(e eventsourcing.Event) error {
	if e.StreamType != "Message" || (e.EventType != "Recorded" && e.EventType != "Imported") {
		return nil
	}

	v, err := eventcatalog.Decode(eventcatalog.Key{StreamType: e.StreamType, EventType: e.EventType}, rawOf(e), false)
	if err != nil {
		return fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
	}

	var n int

	switch d := v.(type) {
	case message.Recorded:
		n = d.Number
	case message.Imported:
		n = d.Number
	}

	h.maxNumber = max(h.maxNumber, n)

	return nil
}

// trackAttachment checks the storage key of an attachment that a verbatim import takes over as the bundle
// has it, and remembers it. The key must be the one AttachFile derives for this attachment of this incident:
// a key of another incident would let the bundle replace, delete or read that incident's file. A copy
// rebuilds every key (see transform.Rekeyer), so it needs no check.
func (h *importHandler) trackAttachment(e eventsourcing.Event) error {
	if h.rekey != nil || e.StreamType != "Message" || e.EventType != "AttachmentAdded" {
		return nil
	}

	v, err := eventcatalog.Decode(eventcatalog.Key{StreamType: e.StreamType, EventType: e.EventType}, rawOf(e), false)
	if err != nil {
		return fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
	}

	added, _ := v.(message.AttachmentAdded)

	want := fmt.Sprintf("incidents/%s/%s", h.target, added.AttachmentID)
	if added.StorageKey != want {
		return fmt.Errorf("%w: attachment %s of message %s does not use the storage key of this incident",
			shared.ErrImportInvalid, added.AttachmentID, e.StreamID)
	}

	h.attachmentKeys[want] = struct{}{}

	return nil
}

func (h *importHandler) Blob(blob outbound.BundleBlob, r io.Reader) error {
	ctx := h.context()

	if h.s.blobs == nil {
		h.skip("attachments are not enabled on this server")

		return nil
	}

	if h.s.maxBlob > 0 && blob.Size > h.s.maxBlob {
		h.skip(fmt.Sprintf("an attachment is larger than the limit of %d bytes", h.s.maxBlob))

		return nil
	}

	key := blob.StorageKey

	if h.rekey != nil {
		mapped, err := h.rekey.MapStorageKey(key)
		if err != nil {
			return fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
		}

		key = mapped
	} else if _, ok := h.attachmentKeys[key]; !ok {
		// Put replaces what is stored under the key and a failed Put deletes it, so a verbatim import
		// writes only under the key of an attachment its own events added (the events come first).
		return fmt.Errorf("%w: a file of the bundle belongs to no attachment of the incident", shared.ErrImportInvalid)
	}

	peek := make([]byte, 512)

	n, err := io.ReadFull(r, peek)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}

	peek = peek[:n]

	mediaType, _, _ := mime.ParseMediaType(http.DetectContentType(peek))
	if !shared.IsAllowedAttachmentType(mediaType) {
		h.skip(fmt.Sprintf("an attachment of type %q is not allowed", mediaType))

		return nil
	}

	if err := h.s.blobs.Put(ctx, key, io.MultiReader(bytes.NewReader(peek), r), blob.Size, mediaType); err != nil {
		_ = h.s.blobs.Delete(context.WithoutCancel(ctx), key)

		return fmt.Errorf("store attachment: %w", err)
	}

	return nil
}

func (h *importHandler) skip(reason string) {
	h.skipped++
	if h.skipped <= 3 {
		h.m.Warnings = append(h.m.Warnings, reason)
	}
}

// note remembers the position of a write.
func (h *importHandler) note(c outbound.Cursor) {
	if len(c) > 0 {
		h.last = c
		h.m.LastCursor = c
	}
}

func (h *importHandler) Trailer(outbound.BundleTrailer) error { return nil }

// finalize makes the imported incident real: it seeds the message counter, makes the importer
// the owner, applies the default access template, repairs the parent link and writes the audit
// event. Everything happens in one transaction, so the incident turns visible all at once.
func (h *importHandler) finalize(ctx context.Context) error {
	s := h.s
	at := s.clock.Now()

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if h.maxNumber > 0 {
			if err := s.counter.Seed(ctx, h.target, h.maxNumber); err != nil {
				return err
			}
		}

		if err := h.finishAccess(ctx, at); err != nil {
			return err
		}

		if err := h.fixParent(ctx, at); err != nil {
			return err
		}

		return h.recordAudit(ctx, at)
	})
	if err != nil {
		return err
	}

	_ = s.notifier.Notify(ctx)

	if h.m.ParentID != nil {
		parent := shared.IncidentID(*h.m.ParentID)

		c, err := s.linker.LinkImportedIncident(ctx, h.target, parent, h.actor)
		if err != nil {
			h.m.Warnings = append(
				h.m.Warnings,
				"the incident was imported but could not be linked to the parent: "+err.Error(),
			)
		}

		h.note(c)
	}

	return nil
}

func (h *importHandler) finishAccess(ctx context.Context, at time.Time) error {
	s := h.s

	a, err := s.accessRepo.Load(ctx, h.target)
	if err != nil {
		return err
	}

	if err := a.GrantRole(
		access.Principal{Kind: access.UserPrincipal, ID: h.actor.Sub},
		access.Owner,
		h.actor.Sub,
		at,
	); err != nil {
		return err
	}

	if s.accessQueries != nil {
		if tmpl, err := s.accessQueries.GetDefaultAccessTemplate(ctx); err == nil {
			if err := a.ChangeAccessMode(tmpl.Mode, h.actor.Sub, at); err != nil {
				return err
			}

			for _, g := range tmpl.Grants {
				// As when an incident is created: a grant the template cannot make is skipped.
				_ = a.GrantRole(g.Principal, g.Role, h.actor.Sub, at)
			}
		}
	}

	c, err := s.accessRepo.Save(ctx, a)
	if err == nil {
		h.note(c)
	}

	return err
}

// fixParent removes a parent link that points to an incident of another server: a copy is its
// own incident, and a verbatim import keeps the link only if the parent exists here.
func (h *importHandler) fixParent(ctx context.Context, at time.Time) error {
	s := h.s

	inc, err := s.incidents.Load(ctx, h.target)
	if err != nil {
		return err
	}

	parent := inc.ParentID()
	if parent == nil {
		return nil
	}

	if h.m.Mode == string(inbound.ImportVerbatim) {
		if _, err := s.incidents.Load(ctx, *parent); err == nil {
			return nil
		} else if !errors.Is(err, shared.ErrNotFound) {
			return err
		}
	}

	if err := inc.UnlinkParent(h.actor.Sub, at); err != nil {
		return err
	}

	c, err := s.incidents.Save(ctx, inc)
	if err == nil {
		h.note(c)
	}

	return err
}

func (h *importHandler) recordAudit(ctx context.Context, at time.Time) error {
	s := h.s

	t, err := s.transfers.Load(ctx, h.target)
	if errors.Is(err, shared.ErrNotFound) {
		t, err = transfer.New(h.target), nil
	}

	if err != nil {
		return err
	}

	err = t.RecordImport(transfer.ImportedFrom{
		SourceInstance:   h.header.SourceInstanceID,
		SourceIncidentID: shared.IncidentID(h.header.IncidentID),
		Mode:             transfer.Mode(h.m.Mode),
		ShiftSeconds:     h.m.ShiftSeconds,
	}, h.actor.Sub, at)
	if errors.Is(err, shared.ErrConflict) {
		return nil // a resumed import that already got this far
	}

	if err != nil {
		return err
	}

	c, err := s.transfers.Save(ctx, t)
	if err == nil {
		h.note(c)
	}

	return err
}

// awaitProjection is the step between "everything is written" and "done": it waits until the
// projector has applied what the import wrote. The projector works in order, and the importer's
// ownership is the last thing written, so once the read models have caught up the incident appears
// in the importer's list with all of its content. If the projector does not catch up in time the
// import still counts as done, with a note, because nothing is wrong with the data.
func (s *ImportService) awaitProjection(ctx context.Context, m *outbound.ImportManifest) error {
	if s.progress == nil || len(m.LastCursor) == 0 {
		return nil
	}

	m.State = outbound.ImportProjecting
	if err := s.save(ctx, m); err != nil {
		return err
	}

	slog.InfoContext(ctx, "waiting for the read models to catch up with an import",
		slog.String("import_id", m.ID.String()), slog.String("incident_id", m.IncidentID.String()))

	deadline := time.NewTimer(s.projectionTimeout)
	defer deadline.Stop()

	tick := time.NewTicker(s.projectionPoll)
	defer tick.Stop()

	for {
		applied, err := s.progress.Applied(ctx, outbound.Cursor(m.LastCursor))
		if err != nil {
			return err
		}

		if applied {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			slog.WarnContext(ctx, "read models did not catch up with an import in time",
				slog.String("import_id", m.ID.String()))

			m.Warnings = append(
				m.Warnings,
				"the incident was imported, but it may take a moment until it appears in the lists",
			)

			return nil
		case <-tick.C:
		}
	}
}

// signatureCollector reads a bundle only to check its signature.
type signatureCollector struct {
	ctx    context.Context //nolint:containedctx // the reader's callbacks carry no context
	s      *ImportService
	header outbound.BundleHeader
	check  SignatureCheck
	digest string
}

func (c *signatureCollector) Header(h outbound.BundleHeader) error { c.header = h; return nil }
func (c *signatureCollector) Events([]eventsourcing.Event) error   { return nil }
func (c *signatureCollector) Blob(outbound.BundleBlob, io.Reader) error {
	return nil
}

func (c *signatureCollector) Trailer(t outbound.BundleTrailer) error {
	c.check = c.s.checkSignature(c.ctx, c.header, t)

	if t.Signature != nil {
		sum := sha256.Sum256(t.Signature.Message)
		c.digest = hex.EncodeToString(sum[:])
	}

	return nil
}

// verifyStaged checks the signature of the staged file again, before the job writes anything. The
// preview is not enough: the key of the signer may have changed since, the file on disk is not
// protected by the signature while it waits, and a person decided on what the preview showed.
//
// It fails if the signature no longer matches, if a signature that was verified at the preview
// cannot be verified now, or if the file is not the one that was previewed. A signature that
// could not be verified at the preview and still cannot be was shown as such and is accepted.
func (s *ImportService) verifyStaged(ctx context.Context, m outbound.ImportManifest) error {
	if m.Preview == nil {
		return fmt.Errorf("%w: no preview", shared.ErrConflict)
	}

	f, err := s.staging.Open(ctx, m.ID)
	if err != nil {
		return err
	}

	defer func() { _ = f.Close() }()

	c := &signatureCollector{ctx: ctx, s: s}
	if err := s.codec.NewReader(f, s.bundleLimits()).Read(c); err != nil {
		return mapBundleError(err)
	}

	was := m.Preview.Signature
	if was == "" {
		was = string(SignatureNone)
	}

	switch {
	case c.check.Status == SignatureInvalid:
		return fmt.Errorf("%w: %s", shared.ErrImportInvalid, c.check.Reason)
	case m.Preview.SignatureDigest != c.digest:
		return fmt.Errorf("%w: the file is not the one that was previewed", shared.ErrImportInvalid)
	case was == string(SignatureVerified) && c.check.Status != SignatureVerified:
		return fmt.Errorf("%w: the signature was verified at the preview but cannot be verified now (%s)",
			shared.ErrImportInvalid, c.check.Reason)
	case was == string(SignatureNone) && c.check.Status != SignatureNone:
		return fmt.Errorf("%w: the file was unsigned at the preview", shared.ErrImportInvalid)
	}

	return nil
}
