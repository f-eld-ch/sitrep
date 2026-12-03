// Package transfer implements the IncidentTransfer aggregate, the audit trail of incident
// exports and imports.
//
// There is one stream per incident. It records who took a copy of the incident out of this
// server and where an incident came from. The stream never travels with an incident: it is
// a local record of this server and is not part of the transferable stream types.
package transfer

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Mode says how an import placed the incident on this server.
type Mode string

const (
	// ModeVerbatim keeps all IDs: the importing server continues the same streams.
	ModeVerbatim Mode = "VERBATIM"
	// ModeCopy gives the incident and everything in it new IDs.
	ModeCopy Mode = "COPY"
)

// StreamID returns the ID of the transfer stream of an incident.
func StreamID(incidentID shared.IncidentID) uuid.UUID {
	return uuid.NewSHA1(uuid.UUID(incidentID), []byte("transfer"))
}

// IncidentTransfer is the audit aggregate of one incident.
type IncidentTransfer struct {
	root eventsourcing.Root

	incidentID shared.IncidentID
	exports    int
	imported   *ImportedFrom
}

// New creates an empty aggregate for the transfer stream of an incident.
func New(incidentID shared.IncidentID) *IncidentTransfer {
	t := &IncidentTransfer{incidentID: incidentID}
	t.root.SetID(StreamID(incidentID))
	eventsourcing.Register(t, Exported{}, ImportedFrom{})

	return t
}

// NewByStreamID creates an empty aggregate for a stream ID whose incident is not known yet.
// The event store uses it when rebuilding from the log; Transition fills in the incident.
func NewByStreamID(id uuid.UUID) *IncidentTransfer {
	t := &IncidentTransfer{}
	t.root.SetID(id)
	eventsourcing.Register(t, Exported{}, ImportedFrom{})

	return t
}

// Root implements eventsourcing.Aggregate.
func (t *IncidentTransfer) Root() *eventsourcing.Root { return &t.root }

// AggregateType implements eventsourcing.Aggregate.
func (t *IncidentTransfer) AggregateType() string { return "IncidentTransfer" }

// OwnerIncidentID implements eventsourcing.Owned.
func (t *IncidentTransfer) OwnerIncidentID() uuid.UUID { return uuid.UUID(t.incidentID) }

// Exports returns how often the incident was exported.
func (t *IncidentTransfer) Exports() int { return t.exports }

// Origin returns where the incident was imported from, or nil for an incident that
// originated on this server.
func (t *IncidentTransfer) Origin() *ImportedFrom { return t.imported }

// Events

// Exported records that a bundle of the incident was produced.
type Exported struct {
	IncidentID      shared.IncidentID `json:"incidentId"`
	WithAttachments bool              `json:"withAttachments"`
}

// ImportedFrom records that the incident on this server came from a bundle.
type ImportedFrom struct {
	IncidentID shared.IncidentID `json:"incidentId"`
	// SourceInstance is the instance ID of the server that wrote the bundle.
	SourceInstance string `json:"sourceInstance"`
	// SourceIncidentID is the ID the incident had in the bundle.
	SourceIncidentID shared.IncidentID `json:"sourceIncidentId"`
	Mode             Mode              `json:"mode"`
	// ShiftSeconds is how far all times were moved; zero when they were kept.
	ShiftSeconds int `json:"shiftSeconds"`
}

// Commands

// RecordExport records an export of the incident.
func (t *IncidentTransfer) RecordExport(withAttachments bool, actor string, at time.Time) error {
	eventsourcing.TrackChange(t, Exported{IncidentID: t.incidentID, WithAttachments: withAttachments}, at, meta(actor))

	return nil
}

// RecordImport records that the incident was imported. An incident is imported once.
func (t *IncidentTransfer) RecordImport(from ImportedFrom, actor string, at time.Time) error {
	if t.imported != nil {
		return shared.ErrConflict
	}

	from.IncidentID = t.incidentID
	eventsourcing.TrackChange(t, from, at, meta(actor))

	return nil
}

// Transition implements eventsourcing.Aggregate. Total, I/O-free.
func (t *IncidentTransfer) Transition(e eventsourcing.Event) error {
	switch d := e.Data.(type) {
	case Exported:
		t.incidentID = d.IncidentID
		t.exports++
	case ImportedFrom:
		t.incidentID = d.IncidentID
		t.imported = &d
	default:
		return fmt.Errorf("transfer.Transition: unhandled event type %T", e.Data)
	}

	return nil
}

func meta(actor string) map[string]any { return map[string]any{"actor": actor} }
