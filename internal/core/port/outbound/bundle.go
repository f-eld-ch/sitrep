package outbound

import (
	"errors"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// BundleFormatVersion is the version of the bundle layout this build writes and reads.
const BundleFormatVersion = 1

// BundleHeader describes a bundle: what it holds and where it came from.
type BundleHeader struct {
	FormatVersion    uint32
	SitrepVersion    string
	SourceInstanceID string
	IncidentID       uuid.UUID
	// EventTypes lists the event types the bundle uses as "StreamType/EventType".
	EventTypes          []string
	ExportedAt          time.Time
	IncludesAttachments bool
	// Signed and Encrypted are reserved: bundles are neither signed nor encrypted yet.
	Signed    bool
	Encrypted bool
}

// BundleBlob describes one attachment stored in a bundle.
type BundleBlob struct {
	StorageKey  string
	ContentType string
	Size        int64
	// SHA256 is the hex SHA-256 of the content. Empty when the source did not record one,
	// in which case the content cannot be verified.
	SHA256 string
}

// BundleStreamHead is the state a bundle claims for one stream at its end.
type BundleStreamHead struct {
	StreamType string
	StreamID   uuid.UUID
	Version    int
	Chain      eventsourcing.Hash
}

// BundleTrailer ends a bundle. Reading a bundle fails if it is missing or does not match
// what was actually read, which is how a cut-off or altered bundle is noticed.
type BundleTrailer struct {
	EventCount int64
	BlobCount  int64
	Heads      []BundleStreamHead
}

// BundleWriter writes a bundle: header first, then events and blobs, then Close.
type BundleWriter interface {
	WriteHeader(h BundleHeader) error
	// WriteEvents appends events in commit order. Each stream's events must start at version 1
	// and follow one another without a gap, because a bundle always holds whole streams.
	WriteEvents(events []eventsourcing.Event) error
	// WriteBlob copies exactly blob.Size bytes from r. If blob.SHA256 is set the content must
	// match it.
	WriteBlob(blob BundleBlob, r io.Reader) error
	// Close writes the trailer and flushes everything. It does not close the underlying writer.
	Close() error
}

// BundleHandler receives the items of a bundle as BundleReader.Read finds them.
type BundleHandler interface {
	Header(h BundleHeader) error
	// Events delivers a batch of events whose hashes and chain have been verified.
	Events(events []eventsourcing.Event) error
	// Blob delivers one attachment. The reader returns exactly blob.Size bytes and then fails
	// instead of reporting io.EOF if the content does not match blob.SHA256, so a consumer that
	// stores the bytes (a blob Put) aborts on corrupt content. Whatever the handler does not read
	// is skipped.
	Blob(blob BundleBlob, r io.Reader) error
	// Trailer is called last, after it has been checked against everything that was read.
	Trailer(t BundleTrailer) error
}

// BundleReader reads and verifies a bundle.
type BundleReader interface {
	// Read walks the whole bundle once and calls the handler for each item. It fails on any
	// malformed frame, hash or chain mismatch, gap in a stream, broken blob, missing or wrong
	// trailer, or when a limit is exceeded.
	Read(h BundleHandler) error
}

// BundleLimits bound what a reader accepts from an untrusted bundle.
type BundleLimits struct {
	// MaxFrameBytes is the largest single frame.
	MaxFrameBytes int
	// MaxEvents is the largest number of events.
	MaxEvents int64
	// MaxBytes is the largest size of the bundle after decompression.
	MaxBytes int64
}

// DefaultBundleLimits are the limits used when none are given.
func DefaultBundleLimits() BundleLimits {
	return BundleLimits{
		MaxFrameBytes: 8 << 20,
		MaxEvents:     2_000_000,
		MaxBytes:      8 << 30,
	}
}

// BundleCodec creates bundle writers and readers.
type BundleCodec interface {
	// NewWriter starts a bundle on w. With compress set the content is zstd-compressed.
	NewWriter(w io.Writer, compress bool) (BundleWriter, error)
	NewReader(r io.Reader, limits BundleLimits) BundleReader
}

// Errors a BundleReader returns, so that the core can tell them apart without importing the codec.
var (
	// ErrBundleInvalid means the bundle is malformed, was cut off, or does not match its own hashes.
	ErrBundleInvalid = errors.New("bundle: invalid")
	// ErrBundleUnsupported means the bundle uses a format or feature this version does not know.
	ErrBundleUnsupported = errors.New("bundle: unsupported")
	// ErrBundleTooLarge means the bundle exceeds a configured limit.
	ErrBundleTooLarge = errors.New("bundle: too large")
)
