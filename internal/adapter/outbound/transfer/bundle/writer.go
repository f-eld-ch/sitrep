package bundle

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"hash"
	"io"
	"slices"
	"strings"

	"github.com/klauspost/compress/zstd"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	transferv1 "github.com/f-eld-ch/sitrep/internal/gen/sitrep/transfer/v1"
)

// NewWriter implements outbound.BundleCodec.
func (Codec) NewWriter(w io.Writer, compress bool) (outbound.BundleWriter, error) {
	flags := byte(0)
	if compress {
		flags |= flagCompress
	}

	if _, err := w.Write(append([]byte(magic), flags)); err != nil {
		return nil, fmt.Errorf("bundle: write preamble: %w", err)
	}

	bw := &writer{frames: w, heads: make(map[streamKey]*streamHead), transcript: sha256.New()}

	if compress {
		enc, err := zstd.NewWriter(w)
		if err != nil {
			return nil, fmt.Errorf("bundle: start compression: %w", err)
		}

		bw.encoder = enc
		bw.frames = enc
	}

	return bw, nil
}

type writer struct {
	frames  io.Writer
	encoder *zstd.Encoder

	headerWritten bool
	closed        bool
	err           error // sticky: after a failure the bundle cannot be completed

	events int64
	blobs  int64
	heads  map[streamKey]*streamHead

	// transcript hashes every frame before the trailer, for the signature.
	transcript hash.Hash
	signer     outbound.BundleSigner
}

// Sign implements outbound.BundleWriter.
func (w *writer) Sign(signer outbound.BundleSigner) { w.signer = signer }

func (w *writer) WriteHeader(h outbound.BundleHeader) error {
	if w.err != nil {
		return w.err
	}

	if w.headerWritten {
		return w.fail(errors.New("bundle: header already written"))
	}

	w.headerWritten = true

	if w.signer != nil {
		h.SigningKeyID = w.signer.KeyID()
	}

	return w.writeFrame(&transferv1.BundleFrame{Frame: &transferv1.BundleFrame_Header{Header: headerToProto(h)}})
}

func (w *writer) WriteEvents(events []eventsourcing.Event) error {
	if w.err != nil {
		return w.err
	}

	if !w.headerWritten {
		return w.fail(errors.New("bundle: events before header"))
	}

	var (
		batch      []*transferv1.Event
		batchBytes int
	)

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}

		err := w.writeFrame(&transferv1.BundleFrame{
			Frame: &transferv1.BundleFrame_Events{Events: &transferv1.EventBatch{Events: batch}},
		})
		batch, batchBytes = nil, 0

		return err
	}

	for _, e := range events {
		message, err := w.eventToProto(e)
		if err != nil {
			return w.fail(err)
		}

		batch = append(batch, message)
		batchBytes += len(message.GetDataJson()) + len(message.GetMetadataJson())

		if len(batch) >= eventBatchEvents || batchBytes >= eventBatchBytes {
			if err := flush(); err != nil {
				return err
			}
		}
	}

	return flush()
}

// eventToProto hashes the event, chains it to the previous event of its stream and returns
// the frame message.
func (w *writer) eventToProto(e eventsourcing.Event) (*transferv1.Event, error) {
	key := streamKey{streamType: e.StreamType, id: e.StreamID}

	head := w.heads[key]
	if head == nil {
		head = &streamHead{}
	}

	if e.Version != head.version+1 {
		return nil, fmt.Errorf("bundle: stream %s/%s: version %d after %d: a bundle holds whole streams without gaps",
			e.StreamType, e.StreamID, e.Version, head.version)
	}

	hash, err := eventsourcing.CanonicalHash(e)
	if err != nil {
		return nil, fmt.Errorf("bundle: %w", err)
	}

	data, err := json.Marshal(e.Data)
	if err != nil {
		return nil, fmt.Errorf("bundle: marshal %s data: %w", e.EventType, err)
	}

	metadata := e.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}

	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("bundle: marshal %s metadata: %w", e.EventType, err)
	}

	chain := eventsourcing.ChainHash(head.chain, hash)
	w.heads[key] = &streamHead{version: e.Version, chain: chain}
	w.events++

	return &transferv1.Event{
		StreamType:   e.StreamType,
		StreamId:     e.StreamID.String(),
		Version:      int32(e.Version), // #nosec G115 -- stream versions are small
		EventType:    e.EventType,
		DataJson:     data,
		MetadataJson: rawMetadata,
		OccurredAt:   timestamppb.New(e.OccurredAt.UTC()),
		RecordedAt:   timestamppb.New(e.RecordedAt.UTC()),
		Sha256:       hash[:],
		ChainSha256:  chain[:],
	}, nil
}

func (w *writer) WriteBlob(blob outbound.BundleBlob, r io.Reader) error {
	if w.err != nil {
		return w.err
	}

	if !w.headerWritten {
		return w.fail(errors.New("bundle: blob before header"))
	}

	if blob.Size < 0 {
		return w.fail(fmt.Errorf("bundle: blob %s has a negative size", blob.StorageKey))
	}

	var (
		hasher = sha256.New()
		buf    = make([]byte, blobChunkSize)
		offset int64
	)

	for {
		want := min(int64(len(buf)), blob.Size-offset)

		n, err := io.ReadFull(r, buf[:want])
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
			return w.fail(fmt.Errorf("bundle: read blob %s: %w", blob.StorageKey, err))
		}

		if int64(n) != want {
			return w.fail(
				fmt.Errorf("bundle: blob %s is %d bytes, expected %d", blob.StorageKey, offset+int64(n), blob.Size),
			)
		}

		_, _ = hasher.Write(buf[:n])

		last := offset+int64(n) == blob.Size
		if err := w.writeFrame(&transferv1.BundleFrame{Frame: &transferv1.BundleFrame_Blob{Blob: &transferv1.BlobChunk{
			StorageKey:  blob.StorageKey,
			ContentType: blob.ContentType,
			Size:        blob.Size,
			Sha256:      strings.TrimPrefix(blob.SHA256, "sha256:"),
			Offset:      offset,
			Data:        buf[:n],
			Last:        last,
		}}}); err != nil {
			return err
		}

		offset += int64(n)

		if last {
			break
		}
	}

	// The source must have nothing more to give.
	var one [1]byte
	if n, _ := r.Read(one[:]); n != 0 {
		return w.fail(fmt.Errorf("bundle: blob %s is longer than the expected %d bytes", blob.StorageKey, blob.Size))
	}

	if want := strings.TrimPrefix(blob.SHA256, "sha256:"); want != "" && hex.EncodeToString(hasher.Sum(nil)) != want {
		return w.fail(fmt.Errorf("bundle: blob %s does not match its checksum", blob.StorageKey))
	}

	w.blobs++

	return nil
}

func (w *writer) Close() error {
	if w.err != nil {
		return w.err
	}

	if w.closed {
		return nil
	}

	w.closed = true

	if !w.headerWritten {
		return w.fail(errors.New("bundle: no header written"))
	}

	trailer := &transferv1.BundleTrailer{EventCount: w.events, BlobCount: w.blobs}

	keys := make([]streamKey, 0, len(w.heads))
	for k := range w.heads {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b streamKey) int {
		if c := strings.Compare(a.streamType, b.streamType); c != 0 {
			return c
		}

		return strings.Compare(a.id.String(), b.id.String())
	})

	for _, k := range keys {
		head := w.heads[k]
		trailer.Heads = append(trailer.Heads, &transferv1.StreamHead{
			StreamType:  k.streamType,
			StreamId:    k.id.String(),
			Version:     int32(head.version), // #nosec G115 -- stream versions are small
			ChainSha256: head.chain[:],
		})
	}

	if w.signer != nil {
		sig, err := w.signer.Sign(signedMessage(w.transcript.Sum(nil)))
		if err != nil {
			return w.fail(fmt.Errorf("bundle: sign: %w", err))
		}

		trailer.Signature = &transferv1.Signature{KeyId: w.signer.KeyID(), Algorithm: signatureAlgorithm, Value: sig}
	}

	if err := w.writeFrame(
		&transferv1.BundleFrame{Frame: &transferv1.BundleFrame_Trailer{Trailer: trailer}},
	); err != nil {
		return err
	}

	if w.encoder != nil {
		if err := w.encoder.Close(); err != nil {
			return w.fail(fmt.Errorf("bundle: finish compression: %w", err))
		}
	}

	return nil
}

func (w *writer) writeFrame(frame *transferv1.BundleFrame) error {
	raw, err := proto.Marshal(frame)
	if err != nil {
		return w.fail(fmt.Errorf("bundle: marshal frame: %w", err))
	}

	var prefix [binary.MaxVarintLen64]byte

	n := binary.PutUvarint(prefix[:], uint64(len(raw)))

	if _, isTrailer := frame.GetFrame().(*transferv1.BundleFrame_Trailer); !isTrailer {
		w.transcript.Write(prefix[:n])
		w.transcript.Write(raw)
	}

	if _, err := w.frames.Write(prefix[:n]); err != nil {
		return w.fail(fmt.Errorf("bundle: write frame: %w", err))
	}

	if _, err := w.frames.Write(raw); err != nil {
		return w.fail(fmt.Errorf("bundle: write frame: %w", err))
	}

	return nil
}

func (w *writer) fail(err error) error {
	if w.err == nil {
		w.err = err
	}

	return err
}
