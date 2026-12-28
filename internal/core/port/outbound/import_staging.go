package outbound

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

// StagingOffsetError is returned by ImportStaging.Append when the chunk does not start where the
// staged file ends. The error carries the current size so the client can resume from there.
type StagingOffsetError struct{ Size int64 }

func (e StagingOffsetError) Error() string { return "chunk does not continue the upload" }

// ErrStagingTooLarge is returned by ImportStaging.Append when the file would exceed the limit.
var ErrStagingTooLarge = errors.New("upload exceeds the size limit")

// ImportState is where an import is in its life.
type ImportState string

const (
	ImportUploading ImportState = "UPLOADING"
	ImportUploaded  ImportState = "UPLOADED"
	ImportReady     ImportState = "READY"
	ImportImporting ImportState = "IMPORTING"
	// ImportProjecting means everything is written and the read models are catching up.
	ImportProjecting  ImportState = "PROJECTING"
	ImportDone        ImportState = "DONE"
	ImportFailed      ImportState = "FAILED"
	ImportInterrupted ImportState = "INTERRUPTED"
)

// ImportPreviewData is what reading a whole staged bundle found out.
type ImportPreviewData struct {
	SourceInstance      string
	SitrepVersion       string
	SourceIncidentID    uuid.UUID
	IncidentName        string
	ExportedAt          time.Time
	FirstEventAt        time.Time
	LastEventAt         time.Time
	Events              int64
	Messages            int
	Layers              int
	Features            int
	Resources           int
	Schadenplaetze      int
	Attachments         int
	AttachmentBytes     int64
	IncludesAttachments bool
	// Unsupported lists event types this server does not know.
	Unsupported []string
	// Exists is true when the incident of the bundle already exists here.
	Exists bool
	// Signed is true when the bundle carries a signature, whether or not it could be verified.
	Signed bool
	// Signature is the outcome of checking it: NONE, VERIFIED, UNVERIFIABLE (the key could not be
	// found) or INVALID. An invalid signature refuses the import before a preview exists.
	Signature string
	// Signer and SignerKeyID name who signed, as far as the bundle says; verified only when
	// Signature is VERIFIED.
	Signer      string
	SignerKeyID string
	// SignatureReason says why a signature could not be verified.
	SignatureReason string
	// SignatureDigest is the hex SHA-256 of what was signed, set for a signed bundle. The import checks
	// that the staged file is still the one that was previewed.
	SignatureDigest string
}

// ImportManifest is the state of one import, kept next to the staged file so that a restart
// finds it again.
type ImportManifest struct {
	ID        uuid.UUID
	Owner     string
	State     ImportState
	CreatedAt time.Time
	UpdatedAt time.Time
	Size      int64

	Preview *ImportPreviewData

	// Set when the import is confirmed.
	Mode       string
	ShiftKind  string
	ShiftTo    *time.Time
	WholeDays  bool
	ParentID   *uuid.UUID
	IncidentID uuid.UUID
	// ShiftSeconds is the time shift that was applied.
	ShiftSeconds int
	// ShiftDays is the shift in whole days (of 24 hours, in UTC) when the import moves by whole days.
	ShiftDays int
	// ShiftFixed is true once the shift is computed, so that a resumed import repeats it exactly.
	ShiftFixed bool

	ProcessedEvents int64
	// Finalized is set once the incident is complete and visible to the importer. A later failure
	// (waiting for the read models) leaves a finished incident, not a partial one.
	Finalized bool
	// LastCursor is the position of the last event the import wrote. The import is done once the
	// read models have reached it.
	LastCursor []byte
	Warnings   []string

	ErrorCode    string
	ErrorMessage string
}

// ImportStaging keeps uploaded bundles and their manifests until they are imported or discarded.
type ImportStaging interface {
	// Create starts an empty upload.
	Create(ctx context.Context, m ImportManifest) error
	// Append writes the next chunk of the upload. It fails with StagingOffsetError if offset is
	// not the current size and with ErrStagingTooLarge if the file would grow beyond max.
	// It returns the new size.
	Append(ctx context.Context, id uuid.UUID, offset int64, r io.Reader, limit int64) (int64, error)
	// Open returns the staged bundle.
	Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, error)
	// Load and Save read and write the manifest. Load returns shared.ErrNotFound for an
	// unknown ID.
	Load(ctx context.Context, id uuid.UUID) (ImportManifest, error)
	Save(ctx context.Context, m ImportManifest) error
	// RemoveFile deletes the staged bundle but keeps the manifest, so the result can still be
	// read after the import.
	RemoveFile(ctx context.Context, id uuid.UUID) error
	// Delete removes the staged bundle and the manifest.
	Delete(ctx context.Context, id uuid.UUID) error
	// List returns all manifests.
	List(ctx context.Context) ([]ImportManifest, error)
}
