package service

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sort"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/eventcatalog"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// exportBatchSize is how many events one read of the store returns while exporting.
const exportBatchSize = 500

// TransferService exports incidents as bundles.
type TransferService struct {
	tx        outbound.Transactor
	events    outbound.EventTransferStore
	codec     outbound.BundleCodec
	incidents outbound.IncidentRepository
	transfers outbound.IncidentTransferRepository
	access    outbound.IncidentAccessChecker
	blobs     outbound.BlobStore
	clock     outbound.Clock
	notifier  outbound.EventNotifier
	tracer    trace.Tracer

	instanceID string
	version    string
	signing    BundleSigning
}

// NewTransferService creates a TransferService. instanceID names this server in the bundles it
// writes and version is the SitRep version; blobs may be nil when attachments are disabled.
func NewTransferService(
	tx outbound.Transactor,
	events outbound.EventTransferStore,
	codec outbound.BundleCodec,
	incidents outbound.IncidentRepository,
	transfers outbound.IncidentTransferRepository,
	accessChecker outbound.IncidentAccessChecker,
	clock outbound.Clock,
	notifier outbound.EventNotifier,
) *TransferService {
	return &TransferService{
		tx: tx, events: events, codec: codec, incidents: incidents, transfers: transfers,
		access: accessChecker, clock: clock, notifier: notifier,
		tracer: otel.Tracer("github.com/f-eld-ch/sitrep/service"),
	}
}

// WithBlobStore enables attachments in exports.
func (s *TransferService) WithBlobStore(blobs outbound.BlobStore) *TransferService {
	s.blobs = blobs

	return s
}

// WithSigning makes exports signed with the signing key of this server.
func (s *TransferService) WithSigning(signing BundleSigning) *TransferService {
	s.signing = signing

	return s
}

// WithInstance sets the instance ID and version written into bundles.
func (s *TransferService) WithInstance(instanceID, version string) *TransferService {
	s.instanceID = instanceID
	s.version = version

	return s
}

// attachment is a file an incident's events say exists.
type attachment struct {
	message shared.MessageID
	added   message.AttachmentAdded
}

// scanIncident reads the incident's transferable events once and returns the event types used
// and the attachments that were added and not removed.
func (s *TransferService) scanIncident(
	ctx context.Context, id shared.IncidentID,
) (types []string, attachments []attachment, events int64, err error) {
	seen := map[string]bool{}
	live := map[shared.AttachmentID]attachment{}

	err = s.forEachEvent(ctx, id, func(batch []eventsourcing.Event) error {
		for _, e := range batch {
			events++

			key := eventcatalog.Key{StreamType: e.StreamType, EventType: e.EventType}
			seen[key.String()] = true

			if e.StreamType != "Message" {
				continue
			}

			raw, ok := e.Data.(jsontext.Value)
			if !ok {
				continue
			}

			switch e.EventType {
			case "AttachmentAdded":
				v, err := eventcatalog.Decode(key, raw, false)
				if err != nil {
					return err
				}

				added, _ := v.(message.AttachmentAdded)
				live[added.AttachmentID] = attachment{message: shared.MessageID(e.StreamID), added: added}
			case "AttachmentRemoved":
				v, err := eventcatalog.Decode(key, raw, false)
				if err != nil {
					return err
				}

				removed, _ := v.(message.AttachmentRemoved)
				delete(live, removed.AttachmentID)
			}
		}

		return nil
	})
	if err != nil {
		return nil, nil, 0, err
	}

	for k := range seen {
		types = append(types, k)
	}

	sort.Strings(types)

	for _, a := range live {
		attachments = append(attachments, a)
	}

	slices.SortFunc(attachments, func(a, b attachment) int {
		switch {
		case a.added.StorageKey < b.added.StorageKey:
			return -1
		case a.added.StorageKey > b.added.StorageKey:
			return 1
		default:
			return 0
		}
	})

	return types, attachments, events, nil
}

// forEachEvent walks the transferable events of an incident in commit order, in batches. Streams
// that stay on this server (access, transfer audit) are left out.
func (s *TransferService) forEachEvent(
	ctx context.Context, id shared.IncidentID, fn func([]eventsourcing.Event) error,
) error {
	var cursor outbound.Cursor

	for {
		batch, next, err := s.events.ReadIncident(ctx, uuid.UUID(id), cursor, exportBatchSize)
		if err != nil {
			return err
		}

		if len(batch) == 0 {
			return nil
		}

		cursor = next

		kept := batch[:0:0]

		for _, e := range batch {
			if eventcatalog.Transferable(e.StreamType) {
				kept = append(kept, e)
			}
		}

		if len(kept) == 0 {
			continue
		}

		if err := fn(kept); err != nil {
			return err
		}
	}
}

// ExportIncident implements inbound.TransferService.
func (s *TransferService) ExportIncident(
	ctx context.Context,
	id shared.IncidentID,
	opts inbound.ExportOptions,
	w io.Writer,
	actor identity.Actor,
) (inbound.ExportResult, error) {
	ctx, span := s.tracer.Start(ctx, "TransferService.ExportIncident",
		trace.WithAttributes(
			attribute.String("incident.id", id.String()),
			attribute.Bool("export.attachments", opts.WithAttachments),
		))
	defer span.End()

	slog.DebugContext(ctx, "exporting incident",
		slog.String("incident_id", id.String()),
		slog.Bool("with_attachments", opts.WithAttachments),
		slog.String("actor", actor.Sub))

	result, err := s.export(ctx, id, opts, w, actor)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)
		logIfUnexpected(ctx, "ExportIncident", err, slog.String("id", id.String()))

		return result, err
	}

	span.SetAttributes(attribute.Int64("export.events", result.Events), attribute.Int("export.blobs", result.Blobs))

	return result, nil
}

func (s *TransferService) export(
	ctx context.Context,
	id shared.IncidentID,
	opts inbound.ExportOptions,
	w io.Writer,
	actor identity.Actor,
) (inbound.ExportResult, error) {
	var result inbound.ExportResult

	if err := requireIncidentAccess(ctx, s.access, actor, id, access.IncidentExport); err != nil {
		return result, err
	}

	if opts.WithAttachments && s.blobs == nil {
		return result, fmt.Errorf("attachments are not enabled on this server: %w", shared.ErrNotSupported)
	}

	if _, err := s.incidents.Load(ctx, id); err != nil {
		return result, err
	}

	types, attachments, events, err := s.scanIncident(ctx, id)
	if err != nil {
		return result, err
	}

	if !opts.WithAttachments {
		attachments = nil
	}

	// The export is recorded before the first byte leaves, because data that left a server
	// cannot be taken back: an export that fails halfway still counts.
	if err := s.recordExport(ctx, id, opts.WithAttachments, actor); err != nil {
		return result, err
	}

	bw, err := s.codec.NewWriter(w, true)
	if err != nil {
		return result, err
	}

	if s.signing != nil {
		info, err := s.signing.ActiveKey(ctx)
		if err != nil {
			return result, fmt.Errorf("signing key: %w", err)
		}

		bw.Sign(&bundleSigner{ctx: ctx, keyID: info.KeyID, key: s.signing})
	}

	err = bw.WriteHeader(outbound.BundleHeader{
		FormatVersion:       outbound.BundleFormatVersion,
		SitrepVersion:       s.version,
		SourceInstanceID:    s.instanceID,
		IncidentID:          uuid.UUID(id),
		EventTypes:          types,
		ExportedAt:          s.clock.Now(),
		IncludesAttachments: opts.WithAttachments,
	})
	if err != nil {
		return result, err
	}

	if err := s.forEachEvent(ctx, id, bw.WriteEvents); err != nil {
		return result, err
	}

	result.Events = events

	for _, a := range attachments {
		wrote, err := s.writeBlob(ctx, bw, a)
		if err != nil {
			return result, err
		}

		if wrote {
			result.Blobs++
		} else {
			result.MissingBlobs++
		}
	}

	if result.MissingBlobs > 0 {
		slog.WarnContext(ctx, "export is missing attachment files",
			slog.String("incident_id", id.String()), slog.Int("missing", result.MissingBlobs))
	}

	return result, bw.Close()
}

// writeBlob copies one attachment into the bundle. It reports false when the file is gone.
func (s *TransferService) writeBlob(ctx context.Context, bw outbound.BundleWriter, a attachment) (bool, error) {
	r, err := s.blobs.Get(ctx, a.added.StorageKey)
	if errors.Is(err, outbound.ErrBlobNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	defer func() { _ = r.Close() }()

	err = bw.WriteBlob(outbound.BundleBlob{
		StorageKey:  a.added.StorageKey,
		ContentType: a.added.ContentType,
		Size:        a.added.Size,
		SHA256:      a.added.Checksum,
	}, r)
	if err != nil {
		return false, fmt.Errorf("export attachment %s: %w", a.added.AttachmentID, err)
	}

	return true, nil
}

func (s *TransferService) recordExport(
	ctx context.Context, id shared.IncidentID, withAttachments bool, actor identity.Actor,
) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		t, err := s.transfers.Load(ctx, id)
		if errors.Is(err, shared.ErrNotFound) {
			t, err = transfer.New(id), nil
		}

		if err != nil {
			return err
		}

		if err := t.RecordExport(withAttachments, actor.Sub, s.clock.Now()); err != nil {
			return err
		}

		_, err = s.transfers.Save(ctx, t)

		return err
	})
	if err != nil {
		return err
	}

	_ = s.notifier.Notify(ctx)

	return nil
}

// rawOf returns the JSON payload of an event read from a store or a bundle.
func rawOf(e eventsourcing.Event) jsontext.Value {
	if raw, ok := e.Data.(jsontext.Value); ok {
		return raw
	}

	b, err := json.Marshal(e.Data)
	if err != nil {
		return nil
	}

	return b
}
