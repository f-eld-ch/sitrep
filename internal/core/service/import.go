package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog/transform"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// importMaxFutureShift is how far into the future the newest entry of an import may be moved.
// It matches the tolerance for message times.
const importMaxFutureShift = 5 * time.Minute

// ParentLinker links a freshly imported incident under a parent.
type ParentLinker interface {
	LinkImportedIncident(
		ctx context.Context, childID, parentID shared.IncidentID, actor identity.Actor,
	) (outbound.Cursor, error)
}

// ImportService imports incidents from uploaded bundles.
//
// An upload is staged on disk, previewed, and then imported by a background job in batches into
// an incident that nobody can see until the last step makes the importer its owner. A failure
// halfway leaves an invisible partial incident that a second confirm completes.
type ImportService struct {
	tx         outbound.Transactor
	events     outbound.EventTransferStore
	codec      outbound.BundleCodec
	staging    outbound.ImportStaging
	incidents  outbound.IncidentRepository
	accessRepo outbound.IncidentAccessRepository
	transfers  outbound.IncidentTransferRepository
	counter    outbound.MessageCounter
	global     outbound.GlobalAccessChecker
	clock      outbound.Clock
	ids        outbound.IDs
	notifier   outbound.EventNotifier
	tracer     trace.Tracer

	accessQueries outbound.AccessQueries
	blobs         outbound.BlobStore
	linker        ParentLinker
	progress      outbound.ProjectionProgress
	ownKeys       OwnKeys
	directory     outbound.KeyDirectory

	projectionPoll    time.Duration
	projectionTimeout time.Duration
	maxSize           int64
	maxBlob           int64
	instanceID        string
	version           string
	baseCtx           context.Context //nolint:containedctx // lifetime of background jobs, set once at construction

	mu      sync.Mutex
	running map[uuid.UUID]struct{}
	// manifestMu serializes the writes of a manifest by the job and its heartbeat.
	manifestMu sync.Mutex
	heartbeat  time.Duration
	wg         sync.WaitGroup
}

// NewImportService creates an ImportService. Jobs run until baseCtx is cancelled.
func NewImportService(
	baseCtx context.Context,
	tx outbound.Transactor,
	events outbound.EventTransferStore,
	codec outbound.BundleCodec,
	staging outbound.ImportStaging,
	incidents outbound.IncidentRepository,
	accessRepo outbound.IncidentAccessRepository,
	transfers outbound.IncidentTransferRepository,
	counter outbound.MessageCounter,
	global outbound.GlobalAccessChecker,
	clock outbound.Clock,
	ids outbound.IDs,
	notifier outbound.EventNotifier,
) *ImportService {
	return &ImportService{
		baseCtx: baseCtx, tx: tx, events: events, codec: codec, staging: staging, incidents: incidents,
		accessRepo: accessRepo, transfers: transfers, counter: counter, global: global, clock: clock,
		ids: ids, notifier: notifier,
		projectionPoll: 100 * time.Millisecond, projectionTimeout: 5 * time.Minute, heartbeat: importHeartbeat,
		tracer:  otel.Tracer("github.com/f-eld-ch/sitrep/service"),
		running: map[uuid.UUID]struct{}{},
	}
}

// WithAccessQueries lets an import apply the default-access template to the new incident.
func (s *ImportService) WithAccessQueries(q outbound.AccessQueries) *ImportService {
	s.accessQueries = q

	return s
}

// WithBlobStore enables attachments in imports. maxBlob caps one attachment (0: no cap).
func (s *ImportService) WithBlobStore(blobs outbound.BlobStore, maxBlob int64) *ImportService {
	s.blobs = blobs
	s.maxBlob = maxBlob

	return s
}

// WithParentLinker enables linking an import under a parent.
func (s *ImportService) WithParentLinker(l ParentLinker) *ImportService {
	s.linker = l

	return s
}

// WithSignatureCheck lets previews verify the signatures of bundles: own is the keys of this server,
// directory finds the published keys of other servers (nil: such signatures stay unverifiable).
func (s *ImportService) WithSignatureCheck(own OwnKeys, directory outbound.KeyDirectory) *ImportService {
	s.ownKeys = own
	s.directory = directory

	return s
}

// WithProjectionProgress makes an import wait, as a step of its own, until the read models have caught
// up with what it wrote, so that "done" means the incident can be seen and used.
func (s *ImportService) WithProjectionProgress(
	p outbound.ProjectionProgress,
	poll, timeout time.Duration,
) *ImportService {
	s.progress = p
	if poll > 0 {
		s.projectionPoll = poll
	}

	if timeout > 0 {
		s.projectionTimeout = timeout
	}

	return s
}

// WithLimits sets the largest upload (0: unlimited).
func (s *ImportService) WithLimits(maxSize int64) *ImportService {
	s.maxSize = maxSize

	return s
}

// WithInstance sets the instance ID and version recorded as the origin of imported events.
func (s *ImportService) WithInstance(instanceID, version string) *ImportService {
	s.instanceID = instanceID
	s.version = version

	return s
}

// Wait blocks until running imports have stopped. Used on shutdown and in tests.
func (s *ImportService) Wait() { s.wg.Wait() }

func (s *ImportService) requireAdmin(ctx context.Context, actor identity.Actor) error {
	if s.global == nil {
		return nil
	}

	ok, err := s.global.Can(ctx, actor.Sub, access.SystemAdminManage)
	if err != nil {
		return err
	}

	if !ok {
		return fmt.Errorf("%w: global action %s", shared.ErrForbidden, access.SystemAdminManage)
	}

	return nil
}

// load returns the manifest of an upload the actor may use. Someone else's upload is reported
// as not found.
func (s *ImportService) load(ctx context.Context, id uuid.UUID, actor identity.Actor) (outbound.ImportManifest, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return outbound.ImportManifest{}, err
	}

	m, err := s.staging.Load(ctx, id)
	if err != nil {
		return outbound.ImportManifest{}, err
	}

	if m.Owner != actor.Sub {
		return outbound.ImportManifest{}, shared.ErrNotFound
	}

	return m, nil
}

func (s *ImportService) save(ctx context.Context, m *outbound.ImportManifest) error {
	s.manifestMu.Lock()
	defer s.manifestMu.Unlock()

	m.UpdatedAt = s.clock.Now()

	return s.staging.Save(ctx, *m)
}

// importHeartbeat is how often a running import says it is alive, and importStaleAfter how long
// without that it counts as stopped. They matter once several pods share the staging directory: a pod
// that starts must not take another pod's running import for one that was cut off.
const (
	importHeartbeat  = 10 * time.Second
	importStaleAfter = 90 * time.Second
)

// beat refreshes the time of the last sign of life of a running import, without touching anything else
// the job wrote to the manifest.
func (s *ImportService) beat(ctx context.Context, id uuid.UUID) {
	s.manifestMu.Lock()
	defer s.manifestMu.Unlock()

	m, err := s.staging.Load(ctx, id)
	if err != nil || (m.State != outbound.ImportImporting && m.State != outbound.ImportProjecting) {
		return
	}

	m.UpdatedAt = s.clock.Now()
	_ = s.staging.Save(ctx, m)
}

// BeginImport implements inbound.ImportService.
func (s *ImportService) BeginImport(ctx context.Context, actor identity.Actor) (inbound.ImportStatus, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return inbound.ImportStatus{}, err
	}

	now := s.clock.Now()
	m := outbound.ImportManifest{
		ID: s.ids.New(), Owner: actor.Sub, State: outbound.ImportUploading, CreatedAt: now, UpdatedAt: now,
	}

	if err := s.staging.Create(ctx, m); err != nil {
		return inbound.ImportStatus{}, err
	}

	return statusOf(m), nil
}

// AppendImportChunk implements inbound.ImportService.
func (s *ImportService) AppendImportChunk(
	ctx context.Context, id uuid.UUID, offset int64, r io.Reader, actor identity.Actor,
) (int64, error) {
	m, err := s.load(ctx, id, actor)
	if err != nil {
		return 0, err
	}

	if m.State != outbound.ImportUploading && m.State != outbound.ImportUploaded {
		return 0, fmt.Errorf("%w: the upload is %s", shared.ErrConflict, m.State)
	}

	size, err := s.staging.Append(ctx, id, offset, r, s.maxSize)
	if err != nil {
		return 0, err
	}

	m.Size = size
	m.State = outbound.ImportUploaded
	m.Preview = nil

	return size, s.save(ctx, &m)
}

// PreviewImport implements inbound.ImportService.
func (s *ImportService) PreviewImport(
	ctx context.Context, id uuid.UUID, actor identity.Actor,
) (inbound.ImportStatus, error) {
	ctx, span := s.tracer.Start(ctx, "ImportService.PreviewImport",
		trace.WithAttributes(attribute.String("import.id", id.String())))
	defer span.End()

	st, err := s.previewImport(ctx, id, actor)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)
	}

	return st, err
}

func (s *ImportService) previewImport(
	ctx context.Context, id uuid.UUID, actor identity.Actor,
) (inbound.ImportStatus, error) {
	m, err := s.load(ctx, id, actor)
	if err != nil {
		return inbound.ImportStatus{}, err
	}

	if m.State != outbound.ImportUploaded && m.State != outbound.ImportReady {
		return inbound.ImportStatus{}, fmt.Errorf("%w: the upload is %s", shared.ErrConflict, m.State)
	}

	preview, err := s.readPreview(ctx, m)
	if err != nil {
		return inbound.ImportStatus{}, err
	}

	m.Preview = preview
	m.State = outbound.ImportReady

	if err := s.save(ctx, &m); err != nil {
		return inbound.ImportStatus{}, err
	}

	return statusOf(m), nil
}

// ConfirmImport implements inbound.ImportService.
func (s *ImportService) ConfirmImport(
	ctx context.Context, id uuid.UUID, opts inbound.ImportOptions, actor identity.Actor,
) (inbound.ImportStatus, error) {
	ctx, span := s.tracer.Start(ctx, "ImportService.ConfirmImport",
		trace.WithAttributes(
			attribute.String("import.id", id.String()),
			attribute.String("import.mode", string(opts.Mode)),
		))
	defer span.End()

	st, err := s.confirmImport(ctx, id, opts, actor)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)
	}

	return st, err
}

func (s *ImportService) confirmImport(
	ctx context.Context, id uuid.UUID, opts inbound.ImportOptions, actor identity.Actor,
) (inbound.ImportStatus, error) {
	m, err := s.load(ctx, id, actor)
	if err != nil {
		return inbound.ImportStatus{}, err
	}

	if err := s.prepareRun(ctx, &m, opts); err != nil {
		return inbound.ImportStatus{}, err
	}

	if !s.claim(id) {
		return inbound.ImportStatus{}, fmt.Errorf("%w: the import is already running", shared.ErrConflict)
	}

	m.State = outbound.ImportImporting
	m.ErrorCode, m.ErrorMessage = "", ""

	if err := s.save(ctx, &m); err != nil {
		s.release(id)

		return inbound.ImportStatus{}, err
	}

	s.wg.Go(func() {
		defer s.release(id)

		s.runImport(s.baseCtx, id, actor)
	})

	return statusOf(m), nil
}

func (s *ImportService) claim(id uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, busy := s.running[id]; busy {
		return false
	}

	s.running[id] = struct{}{}

	return true
}

func (s *ImportService) release(id uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.running, id)
}

// prepareRun validates the options against the preview and fixes everything the job needs, so
// that a resumed job repeats exactly what the first one did.
func (s *ImportService) prepareRun(ctx context.Context, m *outbound.ImportManifest, opts inbound.ImportOptions) error {
	resuming := m.State == outbound.ImportInterrupted || m.State == outbound.ImportFailed

	switch {
	case m.State == outbound.ImportReady, resuming:
	case m.State == outbound.ImportImporting, m.State == outbound.ImportProjecting:
		return fmt.Errorf("%w: the import is already running", shared.ErrConflict)
	default:
		return fmt.Errorf("%w: the upload is %s and cannot be imported", shared.ErrConflict, m.State)
	}

	if m.Preview == nil {
		return fmt.Errorf("%w: preview the upload first", shared.ErrConflict)
	}

	if len(m.Preview.Unsupported) > 0 {
		return fmt.Errorf("%w: unknown event types %v", shared.ErrImportUnsupported, m.Preview.Unsupported)
	}

	if opts.Mode != inbound.ImportVerbatim && opts.Mode != inbound.ImportCopy {
		return fmt.Errorf("%w: unknown import mode %q", shared.ErrInvalidInput, opts.Mode)
	}

	if resuming && m.Mode != string(opts.Mode) {
		return fmt.Errorf("%w: a resumed import keeps its mode %s", shared.ErrInvalidInput, m.Mode)
	}

	if opts.Shift != inbound.ShiftNone && opts.Shift != "" && opts.Mode != inbound.ImportCopy {
		return fmt.Errorf("%w: times can only be moved in a copy", shared.ErrInvalidInput)
	}

	if opts.Shift == inbound.ShiftToTime && opts.ShiftTo == nil {
		return fmt.Errorf("%w: a target time is needed", shared.ErrInvalidInput)
	}

	if opts.Shift == inbound.ShiftToTime && opts.ShiftTo.After(s.clock.Now().Add(importMaxFutureShift)) {
		return fmt.Errorf("%w: the newest entry cannot be moved into the future", shared.ErrInvalidInput)
	}

	source := shared.IncidentID(m.Preview.SourceIncidentID)

	if opts.Mode == inbound.ImportVerbatim && !resuming {
		if _, err := s.incidents.Load(ctx, source); err == nil {
			return fmt.Errorf("%w: the incident already exists here, import it as a copy", shared.ErrImportExists)
		} else if !errors.Is(err, shared.ErrNotFound) {
			return err
		}
	}

	if opts.ParentID != nil {
		if _, err := s.incidents.Load(ctx, *opts.ParentID); err != nil {
			return fmt.Errorf("parent incident: %w", err)
		}

		if s.linker == nil {
			return fmt.Errorf("%w: linking a parent is not available", shared.ErrNotSupported)
		}
	}

	m.Mode = string(opts.Mode)
	m.ShiftKind = string(opts.Shift)
	m.ShiftTo = opts.ShiftTo
	m.WholeDays = opts.WholeDays

	m.ParentID = nil
	if opts.ParentID != nil {
		p := uuid.UUID(*opts.ParentID)
		m.ParentID = &p
	}

	if m.IncidentID == uuid.Nil {
		m.IncidentID = uuid.UUID(source)
		if opts.Mode == inbound.ImportCopy {
			m.IncidentID = s.ids.New()
		}
	}

	if !m.ShiftFixed {
		s.fixShift(m)
	}

	return nil
}

// fixShift works out the shift once, at the first confirm.
func (s *ImportService) fixShift(m *outbound.ImportManifest) {
	m.ShiftFixed = true

	var target time.Time

	switch inbound.ImportShiftKind(m.ShiftKind) {
	case inbound.ShiftToNow:
		target = s.clock.Now()
	case inbound.ShiftToTime:
		target = *m.ShiftTo
	case inbound.ShiftNone:
		return
	default:
		return
	}

	anchor := m.Preview.LastEventAt

	if m.WholeDays {
		// Rounded down, so the newest entry lands at or before the target and never in the future.
		m.ShiftDays = transform.WholeDays(anchor, target)
		m.ShiftSeconds = m.ShiftDays * int(24*time.Hour/time.Second)

		return
	}

	m.ShiftSeconds = int(target.Sub(anchor) / time.Second)
}

// shiftFunc returns the time shift of a confirmed import, or nil for none.
func (s *ImportService) shiftFunc(m outbound.ImportManifest) func(time.Time) time.Time {
	switch inbound.ImportShiftKind(m.ShiftKind) {
	case inbound.ShiftNone:
		return nil
	case inbound.ShiftToNow, inbound.ShiftToTime:
		if m.WholeDays {
			return transform.ShiftWholeDays(m.ShiftDays)
		}

		return transform.ShiftExact(time.Duration(m.ShiftSeconds) * time.Second)
	}

	return nil
}

// GetImportStatus implements inbound.ImportService.
func (s *ImportService) GetImportStatus(
	ctx context.Context, id uuid.UUID, actor identity.Actor,
) (inbound.ImportStatus, error) {
	m, err := s.load(ctx, id, actor)
	if err != nil {
		return inbound.ImportStatus{}, err
	}

	return statusOf(m), nil
}

// DiscardImport implements inbound.ImportService.
func (s *ImportService) DiscardImport(ctx context.Context, id uuid.UUID, actor identity.Actor) error {
	m, err := s.load(ctx, id, actor)
	if err != nil {
		return err
	}

	s.mu.Lock()
	_, busy := s.running[id]
	s.mu.Unlock()

	if busy {
		return fmt.Errorf("%w: the import is running", shared.ErrConflict)
	}

	// An unfinished import leaves its hidden incident behind. Giving the import up marks it for
	// removal: retention archives it in its next run (within the hour), together with whatever else
	// unfinished imports left.
	if (m.State == outbound.ImportInterrupted || m.State == outbound.ImportFailed) && m.IncidentID != uuid.Nil {
		slog.InfoContext(ctx, "discarding an unfinished import",
			slog.String("import_id", id.String()), slog.String("incident_id", m.IncidentID.String()))

		if err := s.markDiscarded(ctx, m, actor); err != nil {
			return err
		}
	}

	return s.staging.Delete(ctx, id)
}

// Recover marks imports that stopped without finishing as interrupted, and removes staged uploads
// older than maxAge. An import counts as stopped when no pod of this server runs it and it has given no
// sign of life for importStaleAfter, so an import that another pod is running is left alone. It is
// meant to run at startup and then every minute.
func (s *ImportService) Recover(ctx context.Context, maxAge time.Duration) error {
	list, err := s.staging.List(ctx)
	if err != nil {
		return err
	}

	now := s.clock.Now()

	for _, m := range list {
		s.mu.Lock()
		_, busy := s.running[m.ID]
		s.mu.Unlock()

		if busy {
			continue
		}

		switch {
		case m.State == outbound.ImportImporting || m.State == outbound.ImportProjecting:
			if now.Sub(m.UpdatedAt) <= importStaleAfter {
				continue
			}

			m.State = outbound.ImportInterrupted
			m.ErrorCode, m.ErrorMessage = "IMPORT_INTERRUPTED", "the server stopped while importing"

			if err := s.save(ctx, &m); err != nil {
				return err
			}
		case now.Sub(m.UpdatedAt) > maxAge && m.State != outbound.ImportInterrupted:
			if err := s.staging.Delete(ctx, m.ID); err != nil {
				return err
			}
		}
	}

	return nil
}

func statusOf(m outbound.ImportManifest) inbound.ImportStatus {
	st := inbound.ImportStatus{
		ID: m.ID, State: string(m.State), UploadedBytes: m.Size, ProcessedEvents: m.ProcessedEvents,
		Finalized: m.Finalized, Warnings: m.Warnings, ErrorCode: m.ErrorCode, ErrorMessage: m.ErrorMessage,
	}

	if p := m.Preview; p != nil {
		st.TotalEvents = p.Events
		st.Preview = &inbound.ImportPreview{
			SourceInstance: p.SourceInstance, SitrepVersion: p.SitrepVersion, SourceIncidentID: p.SourceIncidentID,
			IncidentName: p.IncidentName, ExportedAt: p.ExportedAt, FirstEventAt: p.FirstEventAt,
			LastEventAt: p.LastEventAt, Events: p.Events, Messages: p.Messages, Layers: p.Layers,
			Features: p.Features, Resources: p.Resources, Schadenplaetze: p.Schadenplaetze,
			Attachments: p.Attachments, AttachmentBytes: p.AttachmentBytes,
			IncludesAttachments: p.IncludesAttachments, Unsupported: p.Unsupported, Exists: p.Exists, Signed: p.Signed,
			Signature: p.Signature, Signer: p.Signer, SignerKeyID: p.SignerKeyID, SignatureReason: p.SignatureReason,
		}
	}

	if m.State == outbound.ImportDone && m.IncidentID != uuid.Nil {
		id := shared.IncidentID(m.IncidentID)
		st.IncidentID = &id
	}

	return st
}

// previewCollector reads a bundle once and gathers what a person needs to decide.
type previewCollector struct {
	ctx      context.Context //nolint:containedctx // the reader's callbacks carry no context
	s        *ImportService
	header   outbound.BundleHeader
	data     outbound.ImportPreviewData
	known    map[string]bool
	streams  map[string]map[uuid.UUID]struct{}
	incident *incident.Incident
}

func newPreviewCollector(ctx context.Context, s *ImportService) *previewCollector {
	known := map[string]bool{}
	for _, k := range eventcatalog.Keys() {
		known[k.String()] = true
	}

	return &previewCollector{ctx: ctx, s: s, known: known, streams: map[string]map[uuid.UUID]struct{}{}}
}

func (c *previewCollector) Header(h outbound.BundleHeader) error {
	c.data.SourceInstance = h.SourceInstanceID
	c.data.SitrepVersion = h.SitrepVersion
	c.data.SourceIncidentID = h.IncidentID
	c.data.ExportedAt = h.ExportedAt
	c.data.IncludesAttachments = h.IncludesAttachments
	c.data.Signed = h.Signed
	c.header = h
	c.incident = incident.New(shared.IncidentID(h.IncidentID))

	for _, t := range h.EventTypes {
		if !c.known[t] {
			c.data.Unsupported = append(c.data.Unsupported, t)
		}
	}

	return nil
}

func (c *previewCollector) Events(events []eventsourcing.Event) error {
	for _, e := range events {
		c.data.Events++

		if c.data.FirstEventAt.IsZero() || e.OccurredAt.Before(c.data.FirstEventAt) {
			c.data.FirstEventAt = e.OccurredAt
		}

		if e.OccurredAt.After(c.data.LastEventAt) {
			c.data.LastEventAt = e.OccurredAt
		}

		set := c.streams[e.StreamType]
		if set == nil {
			set = map[uuid.UUID]struct{}{}
			c.streams[e.StreamType] = set
		}

		set[e.StreamID] = struct{}{}

		if e.StreamType == "Incident" && e.StreamID == c.data.SourceIncidentID && len(c.data.Unsupported) == 0 {
			// The name is a convenience; an event that does not apply only leaves it empty.
			if _, ok := e.Data.(jsontext.Value); ok {
				_ = eventsourcing.Apply(c.incident, e)
			}
		}
	}

	return nil
}

func (c *previewCollector) Blob(b outbound.BundleBlob, _ io.Reader) error {
	c.data.Attachments++
	c.data.AttachmentBytes += b.Size

	return nil
}

func (c *previewCollector) Trailer(t outbound.BundleTrailer) error {
	check := c.s.checkSignature(c.ctx, c.header, t)

	c.data.Signature = string(check.Status)
	c.data.Signer = check.Signer
	c.data.SignerKeyID = check.KeyID
	c.data.SignatureReason = check.Reason

	if t.Signature != nil {
		sum := sha256.Sum256(t.Signature.Message)
		c.data.SignatureDigest = hex.EncodeToString(sum[:])
	}

	// A signature that does not match is not a bundle to look at: it was altered or forged.
	if check.Status == SignatureInvalid {
		return fmt.Errorf("%w: %s", shared.ErrImportInvalid, check.Reason)
	}

	return nil
}

func (s *ImportService) readPreview(
	ctx context.Context,
	m outbound.ImportManifest,
) (*outbound.ImportPreviewData, error) {
	f, err := s.staging.Open(ctx, m.ID)
	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	c := newPreviewCollector(ctx, s)
	if err := s.codec.NewReader(f, s.bundleLimits()).Read(c); err != nil {
		return nil, mapBundleError(err)
	}

	c.data.Messages = len(c.streams["Message"])
	c.data.Layers = len(c.streams["Layer"])
	c.data.Features = len(c.streams["Feature"])
	c.data.Resources = len(c.streams["Resource"])
	c.data.Schadenplaetze = len(c.streams["Schadenplatz"])
	c.data.IncidentName = c.incident.Name()

	if _, err := s.incidents.Load(ctx, shared.IncidentID(c.data.SourceIncidentID)); err == nil {
		c.data.Exists = true
	} else if !errors.Is(err, shared.ErrNotFound) {
		return nil, err
	}

	return &c.data, nil
}

func (s *ImportService) bundleLimits() outbound.BundleLimits {
	limits := outbound.DefaultBundleLimits()
	if s.maxSize > 0 {
		limits.MaxBytes = s.maxSize * 8
	}

	return limits
}

// mapBundleError turns what the bundle reader reports into the errors the API presents.
func mapBundleError(err error) error {
	switch {
	case errors.Is(err, outbound.ErrBundleUnsupported):
		return fmt.Errorf("%w: %w", shared.ErrImportUnsupported, err)
	case errors.Is(err, outbound.ErrBundleInvalid), errors.Is(err, outbound.ErrBundleTooLarge):
		return fmt.Errorf("%w: %w", shared.ErrImportInvalid, err)
	default:
		return err
	}
}

// WithHeartbeat sets how often a running import says it is alive (tests use a short one).
func (s *ImportService) WithHeartbeat(d time.Duration) *ImportService {
	s.heartbeat = d

	return s
}

// markDiscarded records on the audit stream of the incident that the import was given up. An import
// that never got as far as writing anything has no such stream, and there is nothing to remove.
func (s *ImportService) markDiscarded(ctx context.Context, m outbound.ImportManifest, actor identity.Actor) error {
	target := shared.IncidentID(m.IncidentID)

	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.transfers.Load(ctx, target)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}

		if err != nil {
			return err
		}

		if err := t.RecordImportDiscarded(m.ID.String(), actor.Sub, s.clock.Now()); err != nil {
			// Another import, or a finished one: not ours to remove.
			if errors.Is(err, shared.ErrNotFound) || errors.Is(err, shared.ErrConflict) {
				return nil
			}

			return err
		}

		if len(t.Root().PendingEvents()) == 0 {
			return nil
		}

		_, err = s.transfers.Save(ctx, t)

		return err
	})
}

// StillUnfinished implements UnfinishedImportGuard. An import that finished is not unfinished; one a
// pod runs, or that was continued and has given a sign of life lately, is not abandoned. A discarded
// one is removed unless it is running.
func (s *ImportService) StillUnfinished(ctx context.Context, c outbound.UnfinishedImport) (bool, error) {
	t, err := s.transfers.Load(ctx, c.IncidentID)
	if errors.Is(err, shared.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if t.Origin() != nil || t.ImportStarted() != c.ImportID {
		return false, nil
	}

	list, err := s.staging.List(ctx)
	if err != nil {
		return false, err
	}

	now := s.clock.Now()

	for _, m := range list {
		if m.IncidentID != uuid.UUID(c.IncidentID) {
			continue
		}

		s.mu.Lock()
		_, busy := s.running[m.ID]
		s.mu.Unlock()

		working := m.State == outbound.ImportImporting || m.State == outbound.ImportProjecting

		if busy || (working && now.Sub(m.UpdatedAt) <= importStaleAfter) {
			return false, nil
		}
	}

	return true, nil
}

// ForgetIncident removes the staged file and the manifest of the import that wrote an incident that
// has been removed. An import that is running is left alone.
func (s *ImportService) ForgetIncident(ctx context.Context, incidentID shared.IncidentID) {
	list, err := s.staging.List(ctx)
	if err != nil {
		slog.WarnContext(ctx, "could not list imports to forget", slog.String("error", err.Error()))

		return
	}

	for _, m := range list {
		if m.IncidentID != uuid.UUID(incidentID) {
			continue
		}

		s.mu.Lock()
		_, busy := s.running[m.ID]
		s.mu.Unlock()

		if busy {
			continue
		}

		if err := s.staging.Delete(ctx, m.ID); err != nil {
			slog.WarnContext(ctx, "could not remove the staged files of a removed import",
				slog.String("import_id", m.ID.String()), slog.String("error", err.Error()))
		}
	}
}
