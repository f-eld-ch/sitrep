package bundle

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"hash"
	"io"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"google.golang.org/protobuf/proto"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	transferv1 "github.com/f-eld-ch/sitrep/internal/gen/sitrep/transfer/v1"
)

// NewReader implements outbound.BundleCodec.
func (Codec) NewReader(r io.Reader, limits outbound.BundleLimits) outbound.BundleReader {
	defaults := outbound.DefaultBundleLimits()
	if limits.MaxFrameBytes <= 0 {
		limits.MaxFrameBytes = defaults.MaxFrameBytes
	}

	if limits.MaxEvents <= 0 {
		limits.MaxEvents = defaults.MaxEvents
	}

	if limits.MaxBytes <= 0 {
		limits.MaxBytes = defaults.MaxBytes
	}

	return &reader{src: r, limits: limits}
}

type reader struct {
	src    io.Reader
	limits outbound.BundleLimits

	frames *bufio.Reader
	heads  map[streamKey]*streamHead
	events int64
	blobs  int64

	// transcript hashes every frame before the trailer, as it was read.
	transcript   hash.Hash
	signingKeyID string
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func (r *reader) Read(h outbound.BundleHandler) error {
	preamble := make([]byte, len(magic)+1)
	if _, err := io.ReadFull(r.src, preamble); err != nil || string(preamble[:len(magic)]) != magic {
		return invalid("not a sitrep bundle")
	}

	payload := r.src

	if preamble[len(magic)]&^flagCompress != 0 {
		return fmt.Errorf("%w: unknown flags 0x%02x", ErrUnsupported, preamble[len(magic)])
	}

	if preamble[len(magic)]&flagCompress != 0 {
		dec, err := zstd.NewReader(r.src, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(64<<20))
		if err != nil {
			return invalid("start decompression: %v", err)
		}
		defer dec.Close()

		payload = dec
	}

	r.frames = bufio.NewReader(&limitedReader{r: payload, remaining: r.limits.MaxBytes})
	r.heads = make(map[streamKey]*streamHead)
	r.transcript = sha256.New()

	frame, err := r.nextFrame()
	if err != nil {
		return err
	}

	header := frame.GetHeader()
	if header == nil {
		return invalid("the first frame is not the header")
	}

	if err := r.checkHeader(header); err != nil {
		return err
	}

	r.signingKeyID = header.GetSigningKeyId()

	if err := h.Header(r.headerFromProto(header)); err != nil {
		return err
	}

	for {
		frame, err := r.nextFrame()
		if err != nil {
			return err
		}

		switch f := frame.GetFrame().(type) {
		case *transferv1.BundleFrame_Events:
			if err := r.handleEvents(f.Events, h); err != nil {
				return err
			}
		case *transferv1.BundleFrame_Blob:
			if err := r.handleBlob(f.Blob, h); err != nil {
				return err
			}
		case *transferv1.BundleFrame_Trailer:
			return r.handleTrailer(f.Trailer, h)
		default:
			return invalid("unexpected frame")
		}
	}
}

func (r *reader) checkHeader(header *transferv1.BundleHeader) error {
	if header.GetFormatVersion() != outbound.BundleFormatVersion {
		return fmt.Errorf("%w: bundle format version %d, this server reads version %d",
			ErrUnsupported, header.GetFormatVersion(), outbound.BundleFormatVersion)
	}

	if header.GetEncryption() != "" {
		return fmt.Errorf("%w: encrypted bundles (%s)", ErrUnsupported, header.GetEncryption())
	}

	if _, err := uuid.Parse(header.GetIncidentId()); err != nil {
		return invalid("header: incident id: %v", err)
	}

	return nil
}

func (r *reader) headerFromProto(header *transferv1.BundleHeader) outbound.BundleHeader {
	id, _ := uuid.Parse(header.GetIncidentId())

	return outbound.BundleHeader{
		FormatVersion:       header.GetFormatVersion(),
		SitrepVersion:       header.GetSitrepVersion(),
		SourceInstanceID:    header.GetSourceInstanceId(),
		IncidentID:          id,
		EventTypes:          header.GetEventTypes(),
		ExportedAt:          timeFromProto(header.GetExportedAt()),
		IncludesAttachments: header.GetIncludesAttachments(),
		SigningKeyID:        header.GetSigningKeyId(),
		Signed:              header.GetSigningKeyId() != "",
		Encrypted:           header.GetEncryption() != "",
	}
}

// nextFrame reads one length-delimited frame. Reaching the end of the data here, before the
// trailer, means the bundle was cut off.
func (r *reader) nextFrame() (*transferv1.BundleFrame, error) {
	size, err := binary.ReadUvarint(r.frames)
	if err != nil {
		if errors.Is(err, errBundleTooLarge) {
			return nil, fmt.Errorf("%w: more than %d bytes", ErrTooLarge, r.limits.MaxBytes)
		}

		return nil, invalid("the bundle is cut off (no trailer)")
	}

	if size > uint64(r.limits.MaxFrameBytes) { // #nosec G115 -- limits are positive
		return nil, fmt.Errorf(
			"%w: a frame of %d bytes exceeds the limit of %d",
			ErrTooLarge,
			size,
			r.limits.MaxFrameBytes,
		)
	}

	raw := make([]byte, size)
	if _, err := io.ReadFull(r.frames, raw); err != nil {
		if errors.Is(err, errBundleTooLarge) {
			return nil, fmt.Errorf("%w: more than %d bytes", ErrTooLarge, r.limits.MaxBytes)
		}

		return nil, invalid("the bundle is cut off inside a frame")
	}

	frame := &transferv1.BundleFrame{}
	if err := proto.Unmarshal(raw, frame); err != nil {
		return nil, invalid("malformed frame: %v", err)
	}

	// Everything before the trailer is signed, exactly as it was written.
	if _, isTrailer := frame.GetFrame().(*transferv1.BundleFrame_Trailer); !isTrailer {
		var prefix [binary.MaxVarintLen64]byte

		n := binary.PutUvarint(prefix[:], size)
		r.transcript.Write(prefix[:n])
		r.transcript.Write(raw)
	}

	return frame, nil
}

func (r *reader) handleEvents(batch *transferv1.EventBatch, h outbound.BundleHandler) error {
	events := make([]eventsourcing.Event, 0, len(batch.GetEvents()))

	for _, message := range batch.GetEvents() {
		if r.events++; r.events > r.limits.MaxEvents {
			return fmt.Errorf("%w: more than %d events", ErrTooLarge, r.limits.MaxEvents)
		}

		e, err := r.verifyEvent(message)
		if err != nil {
			return err
		}

		events = append(events, e)
	}

	return h.Events(events)
}

// verifyEvent decodes an event, recomputes its canonical hash, and checks that it continues
// its stream's chain from version 1 without a gap.
func (r *reader) verifyEvent(message *transferv1.Event) (eventsourcing.Event, error) {
	id, err := uuid.Parse(message.GetStreamId())
	if err != nil {
		return eventsourcing.Event{}, invalid("event stream id: %v", err)
	}

	if message.GetStreamType() == "" || message.GetEventType() == "" {
		return eventsourcing.Event{}, invalid("event without stream or event type")
	}

	metadata := map[string]any{}
	if raw := message.GetMetadataJson(); len(raw) > 0 {
		if err := json.Unmarshal(raw, &metadata); err != nil {
			return eventsourcing.Event{}, invalid("%s metadata: %v", message.GetEventType(), err)
		}
	}

	e := eventsourcing.Event{
		StreamType: message.GetStreamType(),
		StreamID:   id,
		Version:    int(message.GetVersion()),
		EventType:  message.GetEventType(),
		Data:       jsontext.Value(message.GetDataJson()),
		Metadata:   metadata,
		OccurredAt: timeFromProto(message.GetOccurredAt()),
		RecordedAt: timeFromProto(message.GetRecordedAt()),
	}

	key := streamKey{streamType: e.StreamType, id: e.StreamID}

	head := r.heads[key]
	if head == nil {
		head = &streamHead{}
	}

	if e.Version != head.version+1 {
		return eventsourcing.Event{}, invalid(
			"stream %s/%s: version %d after %d",
			e.StreamType,
			e.StreamID,
			e.Version,
			head.version,
		)
	}

	hash, err := eventsourcing.CanonicalHash(e)
	if err != nil {
		return eventsourcing.Event{}, invalid("%s v%d: %v", e.EventType, e.Version, err)
	}

	if !bytes.Equal(hash[:], message.GetSha256()) {
		return eventsourcing.Event{}, invalid("stream %s/%s v%d: the event does not match its hash",
			e.StreamType, e.StreamID, e.Version)
	}

	chain := eventsourcing.ChainHash(head.chain, hash)
	if !bytes.Equal(chain[:], message.GetChainSha256()) {
		return eventsourcing.Event{}, invalid("stream %s/%s v%d: the hash chain is broken",
			e.StreamType, e.StreamID, e.Version)
	}

	r.heads[key] = &streamHead{version: e.Version, chain: chain}

	return e, nil
}

func (r *reader) handleBlob(first *transferv1.BlobChunk, h outbound.BundleHandler) error {
	if first.GetOffset() != 0 {
		return invalid("blob %s starts at offset %d", first.GetStorageKey(), first.GetOffset())
	}

	if first.GetSize() < 0 {
		return invalid("blob %s has a negative size", first.GetStorageKey())
	}

	meta := outbound.BundleBlob{
		StorageKey:  first.GetStorageKey(),
		ContentType: first.GetContentType(),
		Size:        first.GetSize(),
		SHA256:      first.GetSha256(),
	}

	br := &blobReader{r: r, meta: meta, hasher: sha256.New()}
	if err := br.accept(first); err != nil {
		return err
	}

	if err := h.Blob(meta, br); err != nil {
		return err
	}

	// Whatever the handler did not read still has to be consumed (and checked) to stay in step.
	if _, err := io.Copy(io.Discard, br); err != nil {
		return err
	}

	r.blobs++

	return nil
}

func (r *reader) handleTrailer(trailer *transferv1.BundleTrailer, h outbound.BundleHandler) error {
	if trailer.GetEventCount() != r.events || trailer.GetBlobCount() != r.blobs {
		return invalid("the trailer counts %d events and %d blobs, the bundle holds %d and %d",
			trailer.GetEventCount(), trailer.GetBlobCount(), r.events, r.blobs)
	}

	if len(trailer.GetHeads()) != len(r.heads) {
		return invalid("the trailer lists %d streams, the bundle holds %d", len(trailer.GetHeads()), len(r.heads))
	}

	out := outbound.BundleTrailer{EventCount: r.events, BlobCount: r.blobs}

	sig := trailer.GetSignature()
	switch {
	case r.signingKeyID == "" && sig != nil:
		return invalid("the bundle carries a signature but its header names no signing key")
	case r.signingKeyID != "" && sig == nil:
		return invalid("the header names a signing key but the signature is missing (was it removed?)")
	case sig != nil && sig.GetKeyId() != r.signingKeyID:
		return invalid("the signature is made with key %q, the header names %q", sig.GetKeyId(), r.signingKeyID)
	case sig != nil && sig.GetAlgorithm() != signatureAlgorithm:
		return fmt.Errorf("%w: signature algorithm %q", ErrUnsupported, sig.GetAlgorithm())
	case sig != nil:
		out.Signature = &outbound.BundleSignature{
			KeyID: sig.GetKeyId(), Algorithm: sig.GetAlgorithm(), Value: sig.GetValue(),
			Message: signedMessage(r.transcript.Sum(nil)),
		}
	}

	for _, head := range trailer.GetHeads() {
		id, err := uuid.Parse(head.GetStreamId())
		if err != nil {
			return invalid("trailer stream id: %v", err)
		}

		have, ok := r.heads[streamKey{streamType: head.GetStreamType(), id: id}]
		if !ok || have.version != int(head.GetVersion()) || !bytes.Equal(have.chain[:], head.GetChainSha256()) {
			return invalid("the trailer does not match stream %s/%s", head.GetStreamType(), id)
		}

		out.Heads = append(out.Heads, outbound.BundleStreamHead{
			StreamType: head.GetStreamType(), StreamID: id, Version: have.version, Chain: have.chain,
		})
	}

	// Nothing may follow the trailer.
	if _, err := r.frames.ReadByte(); !errors.Is(err, io.EOF) {
		return invalid("data after the trailer")
	}

	slices.SortFunc(out.Heads, func(a, b outbound.BundleStreamHead) int {
		if c := strings.Compare(a.StreamType, b.StreamType); c != 0 {
			return c
		}

		return strings.Compare(a.StreamID.String(), b.StreamID.String())
	})

	return h.Trailer(out)
}

// blobReader streams one blob across its chunk frames.
type blobReader struct {
	r      *reader
	meta   outbound.BundleBlob
	hasher hash.Hash

	chunk  []byte
	offset int64 // bytes of the blob accepted so far
	last   bool
	done   bool
	err    error
}

// accept takes a chunk frame, checking that it continues the blob.
func (b *blobReader) accept(c *transferv1.BlobChunk) error {
	switch {
	case c.GetStorageKey() != b.meta.StorageKey || c.GetSize() != b.meta.Size ||
		c.GetSha256() != b.meta.SHA256 || c.GetContentType() != b.meta.ContentType:
		return invalid("blob %s: a chunk disagrees with the first one", b.meta.StorageKey)
	case c.GetOffset() != b.offset:
		return invalid("blob %s: chunk at offset %d, expected %d", b.meta.StorageKey, c.GetOffset(), b.offset)
	case b.offset+int64(len(c.GetData())) > b.meta.Size:
		return invalid("blob %s is longer than its declared %d bytes", b.meta.StorageKey, b.meta.Size)
	case c.GetLast() && b.offset+int64(len(c.GetData())) != b.meta.Size:
		return invalid(
			"blob %s ends after %d of %d bytes",
			b.meta.StorageKey,
			b.offset+int64(len(c.GetData())),
			b.meta.Size,
		)
	}

	b.chunk = c.GetData()
	b.last = c.GetLast()
	b.offset += int64(len(c.GetData()))
	_, _ = b.hasher.Write(c.GetData())

	return nil
}

func (b *blobReader) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}

	for len(b.chunk) == 0 {
		if b.done {
			return 0, io.EOF
		}

		if b.last {
			b.done = true

			want := strings.TrimPrefix(b.meta.SHA256, "sha256:")
			if want != "" && hex.EncodeToString(b.hasher.Sum(nil)) != want {
				b.err = invalid("blob %s does not match its checksum", b.meta.StorageKey)

				return 0, b.err
			}

			return 0, io.EOF
		}

		frame, err := b.r.nextFrame()
		if err != nil {
			b.err = err

			return 0, err
		}

		chunk := frame.GetBlob()
		if chunk == nil {
			b.err = invalid("blob %s is interrupted by another frame", b.meta.StorageKey)

			return 0, b.err
		}

		if err := b.accept(chunk); err != nil {
			b.err = err

			return 0, err
		}
	}

	n := copy(p, b.chunk)
	b.chunk = b.chunk[n:]

	return n, nil
}

var errBundleTooLarge = errors.New("bundle exceeds the size limit")

// limitedReader fails, instead of ending silently, when more than remaining bytes are read.
type limitedReader struct {
	r         io.Reader
	remaining int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.remaining <= 0 {
		var one [1]byte
		if n, _ := l.r.Read(one[:]); n > 0 {
			return 0, errBundleTooLarge
		}

		return 0, io.EOF
	}

	if int64(len(p)) > l.remaining {
		p = p[:l.remaining]
	}

	n, err := l.r.Read(p)
	l.remaining -= int64(n)

	return n, err
}
