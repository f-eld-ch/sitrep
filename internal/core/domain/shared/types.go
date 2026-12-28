// Package shared contains value types, typed errors and enums shared across all
// domain aggregates. It must remain free of infrastructure imports.
package shared

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ──────────────────────────────────────────────────────────────────────────────
// Typed identifiers (newtype pattern over uuid.UUID)
// ──────────────────────────────────────────────────────────────────────────────

type (
	IncidentID     uuid.UUID
	MessageID      uuid.UUID
	LayerID        uuid.UUID
	FeatureID      uuid.UUID
	DivisionID     uuid.UUID
	AttachmentID   uuid.UUID
	SchadenplatzID uuid.UUID
	ResourceID     uuid.UUID
)

func (id IncidentID) String() string     { return uuid.UUID(id).String() }
func (id MessageID) String() string      { return uuid.UUID(id).String() }
func (id LayerID) String() string        { return uuid.UUID(id).String() }
func (id FeatureID) String() string      { return uuid.UUID(id).String() }
func (id DivisionID) String() string     { return uuid.UUID(id).String() }
func (id AttachmentID) String() string   { return uuid.UUID(id).String() }
func (id SchadenplatzID) String() string { return uuid.UUID(id).String() }
func (id ResourceID) String() string     { return uuid.UUID(id).String() }

func (id IncidentID) MarshalText() ([]byte, error)     { return uuid.UUID(id).MarshalText() }
func (id MessageID) MarshalText() ([]byte, error)      { return uuid.UUID(id).MarshalText() }
func (id LayerID) MarshalText() ([]byte, error)        { return uuid.UUID(id).MarshalText() }
func (id FeatureID) MarshalText() ([]byte, error)      { return uuid.UUID(id).MarshalText() }
func (id DivisionID) MarshalText() ([]byte, error)     { return uuid.UUID(id).MarshalText() }
func (id AttachmentID) MarshalText() ([]byte, error)   { return uuid.UUID(id).MarshalText() }
func (id SchadenplatzID) MarshalText() ([]byte, error) { return uuid.UUID(id).MarshalText() }
func (id ResourceID) MarshalText() ([]byte, error)     { return uuid.UUID(id).MarshalText() }

func (id *IncidentID) UnmarshalText(b []byte) error     { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *MessageID) UnmarshalText(b []byte) error      { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *LayerID) UnmarshalText(b []byte) error        { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *FeatureID) UnmarshalText(b []byte) error      { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *DivisionID) UnmarshalText(b []byte) error     { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *AttachmentID) UnmarshalText(b []byte) error   { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *SchadenplatzID) UnmarshalText(b []byte) error { return (*uuid.UUID)(id).UnmarshalText(b) }
func (id *ResourceID) UnmarshalText(b []byte) error     { return (*uuid.UUID)(id).UnmarshalText(b) }

func ParseIncidentID(s string) (IncidentID, error) {
	id, err := uuid.Parse(s)
	return IncidentID(id), err
}

func ParseMessageID(s string) (MessageID, error) {
	id, err := uuid.Parse(s)
	return MessageID(id), err
}

func ParseLayerID(s string) (LayerID, error) {
	id, err := uuid.Parse(s)
	return LayerID(id), err
}

func ParseFeatureID(s string) (FeatureID, error) {
	id, err := uuid.Parse(s)
	return FeatureID(id), err
}

func ParseDivisionID(s string) (DivisionID, error) {
	id, err := uuid.Parse(s)
	return DivisionID(id), err
}

func ParseAttachmentID(s string) (AttachmentID, error) {
	id, err := uuid.Parse(s)
	return AttachmentID(id), err
}

func ParseSchadenplatzID(s string) (SchadenplatzID, error) {
	id, err := uuid.Parse(s)
	return SchadenplatzID(id), err
}

func ParseResourceID(s string) (ResourceID, error) {
	id, err := uuid.Parse(s)
	return ResourceID(id), err
}

// ──────────────────────────────────────────────────────────────────────────────
// Enums
// ──────────────────────────────────────────────────────────────────────────────

type Medium string

const (
	MediumRadio Medium = "RADIO"
	MediumPhone Medium = "PHONE"
	MediumEmail Medium = "EMAIL"
	MediumOther Medium = "OTHER"
)

// DivisionKind classifies system-managed divisions. The zero value is a regular,
// user-managed division.
type DivisionKind string

const (
	DivisionKindStandard   DivisionKind = ""
	DivisionKindMessageMap DivisionKind = "MESSAGE_MAP"
)

// LayerKind classifies system-managed layers. The zero value is a regular layer.
type LayerKind string

const (
	LayerKindStandard   LayerKind = ""
	LayerKindMessageMap LayerKind = "MESSAGE_MAP"
)

// Fallback labels for system-managed entities. Clients render a translated label
// based on the kind; these only back stored data and non-localised consumers.
const (
	MessageMapDivisionName        = "Karte"
	MessageMapDivisionDescription = "Nachrichtenkarte"
	MessageMapLayerName           = "Nachrichtenkarte"
)

type TriageStatus string

const (
	TriagePending  TriageStatus = "PENDING"
	TriageDone     TriageStatus = "DONE"
	TriageReset    TriageStatus = "RESET"
	TriageMoreInfo TriageStatus = "MOREINFO"
)

type PriorityStatus string

const (
	PriorityNormal PriorityStatus = "NORMAL"
	PriorityHigh   PriorityStatus = "HIGH"
	// CRITICAL is intentionally absent — legacy rows map to HIGH on import.
)

type CloseReason string

const (
	ReasonManual      CloseReason = "MANUAL"
	ReasonAutoTimeout CloseReason = "AUTO_TIMEOUT"
	ReasonParent      CloseReason = "PARENT_CLOSED"
)

type DeleteReason string

const (
	DeleteReasonManual        DeleteReason = "MANUAL"
	DeleteReasonParentDeleted DeleteReason = "PARENT_DELETED"
	DeleteReasonPurge         DeleteReason = "PURGE"
	DeleteReasonLayerRemoved  DeleteReason = "LAYER_REMOVED"
)

// ──────────────────────────────────────────────────────────────────────────────
// Typed domain errors — map to extensions.code in the GraphQL response
// ──────────────────────────────────────────────────────────────────────────────

var (
	ErrNotFound          = errors.New("NOT_FOUND")
	ErrIncidentNotOpen   = errors.New("INCIDENT_NOT_OPEN")
	ErrIncidentNotClosed = errors.New("INCIDENT_NOT_CLOSED")
	ErrIncidentDeleted   = errors.New("INCIDENT_DELETED")
	ErrAlreadyClosed     = errors.New("ALREADY_CLOSED")
	ErrAlreadyOpen       = errors.New("ALREADY_OPEN")
	ErrForbidden         = errors.New("FORBIDDEN")
	ErrInvalidInput      = errors.New("INVALID_INPUT")
	ErrInvalidParent     = errors.New("INVALID_PARENT_INCIDENT")
	ErrConflict          = errors.New("CONFLICT")

	// ErrImportInvalid means an uploaded bundle is damaged, cut off or does not match its own hashes.
	ErrImportInvalid = errors.New("IMPORT_INVALID")
	// ErrImportUnsupported means a bundle needs a newer version of this server or uses a feature it lacks.
	ErrImportUnsupported = errors.New("IMPORT_UNSUPPORTED")
	// ErrImportExists means the incident of a bundle already exists on this server.
	ErrImportExists = errors.New("IMPORT_EXISTS")
	// ErrNotSupported is returned when the requested operation is not enabled
	// in this deployment (e.g. attachments storage is not configured).
	ErrNotSupported = errors.New("NOT_SUPPORTED")

	// ErrSchadenplatzMerged is returned when an operation targets a Schadenplatz
	// that has already been merged into the default one.
	ErrSchadenplatzMerged = errors.New("SCHADENPLATZ_MERGED")

	// ErrNotTriagedToDivision is returned when a division acts on a message it is not
	// currently triaged to.
	ErrNotTriagedToDivision = errors.New("NOT_TRIAGED_TO_DIVISION")

	// ErrBeforeFeaturePlaced is returned when a feature change takes effect before the
	// feature itself was placed on the map timeline.
	ErrBeforeFeaturePlaced = errors.New("BEFORE_FEATURE_PLACED")

	// ErrFeatureHasLaterChanges is returned when a feature would be removed at a time
	// that precedes changes already recorded for it.
	ErrFeatureHasLaterChanges = errors.New("FEATURE_HAS_LATER_CHANGES")

	// ErrMessageTimeLocked is returned when the time of a message that has been triaged is
	// changed. What was drawn and acknowledged for it is tied to that time.
	ErrMessageTimeLocked = errors.New("MESSAGE_TIME_LOCKED")

	// ErrFeatureNotRemoved is returned when a feature that is still on the map is restored.
	ErrFeatureNotRemoved = errors.New("FEATURE_NOT_REMOVED")

	// ErrBeforeFeatureRemoved is returned when a feature would be restored at a time
	// that precedes its removal.
	ErrBeforeFeatureRemoved = errors.New("BEFORE_FEATURE_REMOVED")

	// ErrCasualtyBelowZero is returned when a casualty delta would make a total
	// go negative.
	ErrCasualtyBelowZero = errors.New("CASUALTY_BELOW_ZERO")
)

// ValidationError carries a field-level message suitable for the API response.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

func (e ValidationError) Unwrap() error { return ErrInvalidInput }

// allowedAttachmentTypes is the set of MIME types permitted for attachments.
// SVG and HTML are intentionally excluded to prevent stored XSS.
var allowedAttachmentTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"image/tiff":      true,
	"application/pdf": true,
	"application/zip": true,
}

// IsAllowedAttachmentType reports whether files of this media type (without parameters) may be
// attached to a message, whether uploaded or imported.
func IsAllowedAttachmentType(mediaType string) bool { return allowedAttachmentTypes[mediaType] }
