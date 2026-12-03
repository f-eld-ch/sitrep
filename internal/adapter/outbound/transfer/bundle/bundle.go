// Package bundle reads and writes `.sitrep` bundles: an incident's events and attachments
// as a sequence of protobuf frames, optionally zstd-compressed.
//
// Layout: the 7 bytes "SITREPB", one byte of flags (bit 0: the rest is zstd-compressed),
// then length-delimited BundleFrame messages (an unsigned varint length, then the message):
// a header, any number of event batches and blobs (as chunks), and a trailer.
//
// A reader treats a bundle as untrusted input. It checks every event's canonical hash and
// its chain, that streams start at version 1 and have no gaps, that blobs match their
// checksum, and that the trailer agrees with what was read, within size limits.
package bundle

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	transferv1 "github.com/f-eld-ch/sitrep/internal/gen/sitrep/transfer/v1"
)

var (
	// ErrInvalid means the bundle is malformed, was cut off, or does not match its own hashes.
	ErrInvalid = outbound.ErrBundleInvalid
	// ErrUnsupported means the bundle uses a format or feature this version does not know.
	ErrUnsupported = outbound.ErrBundleUnsupported
	// ErrTooLarge means the bundle exceeds a configured limit.
	ErrTooLarge = outbound.ErrBundleTooLarge
)

const (
	magic        = "SITREPB"
	flagCompress = 0x01

	// blobChunkSize is the size of one blob chunk frame.
	blobChunkSize = 256 << 10
	// eventBatchEvents and eventBatchBytes bound one event frame, well below the frame limit.
	eventBatchEvents = 500
	eventBatchBytes  = 1 << 20
)

// Codec is the outbound.BundleCodec backed by protobuf frames and zstd.
type Codec struct{}

var _ outbound.BundleCodec = Codec{}

type streamKey struct {
	streamType string
	id         uuid.UUID
}

type streamHead struct {
	version int
	chain   eventsourcing.Hash
}

func headerToProto(h outbound.BundleHeader) *transferv1.BundleHeader {
	return &transferv1.BundleHeader{
		FormatVersion:       h.FormatVersion,
		SitrepVersion:       h.SitrepVersion,
		SourceInstanceId:    h.SourceInstanceID,
		IncidentId:          h.IncidentID.String(),
		EventTypes:          h.EventTypes,
		ExportedAt:          timestamppb.New(h.ExportedAt.UTC()),
		IncludesAttachments: h.IncludesAttachments,
		SigningKeyId:        h.SigningKeyID,
	}
}

func timeFromProto(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}

	return ts.AsTime().UTC()
}

// signatureAlgorithm is the algorithm named in a bundle's signature.
const signatureAlgorithm = "Ed25519"

// signedMessage is what a bundle's signature is made over: a domain prefix, so that the signature
// cannot be mistaken for one made for another purpose, and the digest of the transcript.
func signedMessage(digest []byte) []byte {
	return append([]byte("sitrep-bundle-v1\x00"), digest...)
}
