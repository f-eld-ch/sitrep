package bundle_test

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/bundle"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

var (
	incidentID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	streamOne  = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	streamTwo  = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	baseTime   = time.Date(2026, 5, 6, 7, 8, 9, 123456000, time.UTC)
)

func event(stream uuid.UUID, version int, eventType, data string) eventsourcing.Event {
	return eventsourcing.Event{
		StreamType: "Message",
		StreamID:   stream,
		Version:    version,
		EventType:  eventType,
		Data:       jsontext.Value(data),
		Metadata:   map[string]any{"actor": "alice"},
		OccurredAt: baseTime.Add(time.Duration(version) * time.Minute),
		RecordedAt: baseTime.Add(time.Duration(version)*time.Minute + time.Second),
	}
}

func sampleEvents() []eventsourcing.Event {
	return []eventsourcing.Event{
		event(streamOne, 1, "Recorded", `{"content":"one"}`),
		event(streamTwo, 1, "Recorded", `{"content":"two"}`),
		event(streamOne, 2, "Corrected", `{"content":"one, corrected"}`),
	}
}

func header() outbound.BundleHeader {
	return outbound.BundleHeader{
		FormatVersion:       outbound.BundleFormatVersion,
		SitrepVersion:       "test",
		SourceInstanceID:    "server-a",
		IncidentID:          incidentID,
		EventTypes:          []string{"Message/Corrected", "Message/Recorded"},
		ExportedAt:          baseTime,
		IncludesAttachments: true,
	}
}

type blobItem struct {
	meta outbound.BundleBlob
	data []byte
}

func blobOf(key string, size int) blobItem {
	data := bytes.Repeat([]byte("0123456789abcdef"), size/16+1)[:size]

	return blobItem{meta: outbound.BundleBlob{StorageKey: key, ContentType: "image/png", Size: int64(size)}, data: data}
}

func write(t *testing.T, compress bool, events []eventsourcing.Event, blobs ...blobItem) []byte {
	t.Helper()

	var buf bytes.Buffer

	w, err := bundle.Codec{}.NewWriter(&buf, compress)
	require.NoError(t, err)
	require.NoError(t, w.WriteHeader(header()))
	require.NoError(t, w.WriteEvents(events))

	for _, b := range blobs {
		meta := b.meta
		meta.SHA256 = sha256Hex(b.data)
		require.NoError(t, w.WriteBlob(meta, bytes.NewReader(b.data)))
	}

	require.NoError(t, w.Close())

	return buf.Bytes()
}

// collector records everything a reader delivers.
type collector struct {
	header  outbound.BundleHeader
	events  []eventsourcing.Event
	blobs   map[string][]byte
	trailer outbound.BundleTrailer
}

func newCollector() *collector { return &collector{blobs: map[string][]byte{}} }

func (c *collector) Header(h outbound.BundleHeader) error { c.header = h; return nil }
func (c *collector) Events(e []eventsourcing.Event) error {
	c.events = append(c.events, e...)
	return nil
}

func (c *collector) Trailer(t outbound.BundleTrailer) error {
	c.trailer = t
	return nil
}

func (c *collector) Blob(meta outbound.BundleBlob, r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	c.blobs[meta.StorageKey] = data

	return nil
}

func read(data []byte, limits outbound.BundleLimits) (*collector, error) {
	c := newCollector()
	err := bundle.Codec{}.NewReader(bytes.NewReader(data), limits).Read(c)

	return c, err
}

func TestBundle_RoundTrips(t *testing.T) {
	t.Parallel()

	blobs := []blobItem{
		blobOf("incidents/i/small", 100),
		blobOf("incidents/i/empty", 0),
		blobOf("incidents/i/big", 700<<10),
	}

	for _, compress := range []bool{false, true} {
		t.Run(fmt.Sprintf("compressed=%v", compress), func(t *testing.T) {
			t.Parallel()

			got, err := read(write(t, compress, sampleEvents(), blobs...), outbound.BundleLimits{})
			require.NoError(t, err)

			assert.Equal(t, header().IncidentID, got.header.IncidentID)
			assert.Equal(t, "server-a", got.header.SourceInstanceID)
			assert.True(t, got.header.IncludesAttachments)
			assert.False(t, got.header.Signed)
			assert.WithinDuration(t, baseTime, got.header.ExportedAt, time.Microsecond)

			want := sampleEvents()
			require.Len(t, got.events, len(want))

			for i := range want {
				wantHash, err := eventsourcing.CanonicalHash(want[i])
				require.NoError(t, err)

				gotHash, err := eventsourcing.CanonicalHash(got.events[i])
				require.NoError(t, err)

				assert.Equal(t, wantHash, gotHash, "event %d", i)
				assert.True(t, want[i].OccurredAt.Equal(got.events[i].OccurredAt))
				assert.True(t, want[i].RecordedAt.Equal(got.events[i].RecordedAt))
				assert.Equal(t, "alice", got.events[i].Metadata["actor"])
			}

			require.Len(t, got.blobs, len(blobs))

			for _, b := range blobs {
				assert.Equal(t, b.data, got.blobs[b.meta.StorageKey], b.meta.StorageKey)
			}

			assert.EqualValues(t, 3, got.trailer.EventCount)
			assert.EqualValues(t, 3, got.trailer.BlobCount)
			assert.Len(t, got.trailer.Heads, 2)
		})
	}
}

func TestBundle_AnEmptyIncidentRoundTrips(t *testing.T) {
	t.Parallel()

	got, err := read(write(t, true, nil), outbound.BundleLimits{})
	require.NoError(t, err)
	assert.Empty(t, got.events)
	assert.Empty(t, got.trailer.Heads)
}

func TestBundle_TheCompressedFormIsSmallerForRepetitiveContent(t *testing.T) {
	t.Parallel()

	plain := write(t, false, sampleEvents(), blobOf("incidents/i/x", 200<<10))
	compressed := write(t, true, sampleEvents(), blobOf("incidents/i/x", 200<<10))

	assert.Less(t, len(compressed), len(plain)/4)
}

func TestWriter_RefusesWhatCannotBeReadBack(t *testing.T) {
	t.Parallel()

	newWriter := func(t *testing.T) outbound.BundleWriter {
		t.Helper()

		w, err := bundle.Codec{}.NewWriter(io.Discard, false)
		require.NoError(t, err)

		return w
	}

	t.Run("events before the header", func(t *testing.T) {
		t.Parallel()
		require.Error(t, newWriter(t).WriteEvents(sampleEvents()))
	})

	t.Run("a stream that does not start at version 1", func(t *testing.T) {
		t.Parallel()

		w := newWriter(t)
		require.NoError(t, w.WriteHeader(header()))
		require.Error(t, w.WriteEvents([]eventsourcing.Event{event(streamOne, 2, "Corrected", `{}`)}))
	})

	t.Run("a gap in a stream", func(t *testing.T) {
		t.Parallel()

		w := newWriter(t)
		require.NoError(t, w.WriteHeader(header()))
		require.Error(t, w.WriteEvents([]eventsourcing.Event{
			event(streamOne, 1, "Recorded", `{}`), event(streamOne, 3, "Corrected", `{}`),
		}))
	})

	t.Run("a blob with the wrong size", func(t *testing.T) {
		t.Parallel()

		w := newWriter(t)
		require.NoError(t, w.WriteHeader(header()))
		require.Error(t, w.WriteBlob(outbound.BundleBlob{StorageKey: "k", Size: 10}, bytes.NewReader([]byte("short"))))
		require.Error(t, w.Close(), "a failed writer cannot produce a bundle")
	})

	t.Run("a blob that does not match its checksum", func(t *testing.T) {
		t.Parallel()

		w := newWriter(t)
		require.NoError(t, w.WriteHeader(header()))
		require.Error(t, w.WriteBlob(
			outbound.BundleBlob{
				StorageKey: "k",
				Size:       5,
				SHA256:     sha256Hex([]byte("other")),
			},
			bytes.NewReader([]byte("hello")),
		))
	})

	t.Run("a bundle without a header", func(t *testing.T) {
		t.Parallel()
		require.Error(t, newWriter(t).Close())
	})
}

func TestReader_RefusesDamagedBundles(t *testing.T) {
	t.Parallel()

	valid := write(t, false, sampleEvents(), blobOf("incidents/i/a", 600<<10))

	t.Run("not a bundle", func(t *testing.T) {
		t.Parallel()

		_, err := read([]byte("PK\x03\x04 this is a zip file"), outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrInvalid)
	})

	t.Run("cut off at any point", func(t *testing.T) {
		t.Parallel()

		small := write(t, false, sampleEvents(), blobOf("incidents/i/a", 300))

		for cut := range len(small) - 1 {
			_, err := read(small[:cut], outbound.BundleLimits{})
			require.Error(t, err, "a bundle cut at byte %d of %d must not be accepted", cut, len(small))
		}

		// A large bundle cut inside its blob.
		_, err := read(valid[:len(valid)/2], outbound.BundleLimits{})
		require.Error(t, err)
	})

	t.Run("changed event content", func(t *testing.T) {
		t.Parallel()

		tampered := bytes.Replace(valid, []byte(`"content":"two"`), []byte(`"content":"TWO"`), 1)
		require.NotEqual(t, valid, tampered)

		_, err := read(tampered, outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrInvalid)
	})

	t.Run("changed blob content", func(t *testing.T) {
		t.Parallel()

		tampered := bytes.Replace(valid, []byte("0123456789abcdef"), []byte("0123456789abcdeX"), 1)
		require.NotEqual(t, valid, tampered)

		_, err := read(tampered, outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrInvalid)
	})

	t.Run("data after the trailer", func(t *testing.T) {
		t.Parallel()

		_, err := read(append(bytes.Clone(valid), 0x01), outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrInvalid)
	})

	t.Run("every single flipped bit is either caught or harmless", func(t *testing.T) {
		t.Parallel()

		small := write(t, false, sampleEvents())

		for i := range small {
			for bit := range 8 {
				flipped := bytes.Clone(small)
				flipped[i] ^= 1 << bit

				// It must never panic. If it is accepted, the flip landed in something the
				// bundle does not vouch for (the export time, a timestamp, the source name).
				got, err := read(flipped, outbound.BundleLimits{})
				if err != nil {
					continue
				}

				assert.Len(t, got.events, 3, "byte %d bit %d", i, bit)
			}
		}
	})
}

func TestReader_RefusesUnsupportedBundles(t *testing.T) {
	t.Parallel()

	t.Run("a newer format version", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		w, err := bundle.Codec{}.NewWriter(&buf, false)
		require.NoError(t, err)

		h := header()
		h.FormatVersion = 99

		require.NoError(t, w.WriteHeader(h))
		require.NoError(t, w.Close())

		_, err = read(buf.Bytes(), outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrUnsupported)
	})

	t.Run("unknown flags", func(t *testing.T) {
		t.Parallel()

		valid := write(t, false, nil)
		valid[len("SITREPB")] = 0x80

		_, err := read(valid, outbound.BundleLimits{})
		require.ErrorIs(t, err, bundle.ErrUnsupported)
	})
}

func TestReader_EnforcesLimits(t *testing.T) {
	t.Parallel()

	t.Run("too many events", func(t *testing.T) {
		t.Parallel()

		_, err := read(write(t, false, sampleEvents()), outbound.BundleLimits{MaxEvents: 2})
		require.ErrorIs(t, err, bundle.ErrTooLarge)
	})

	t.Run("a frame larger than the limit", func(t *testing.T) {
		t.Parallel()

		_, err := read(
			write(t, false, sampleEvents(), blobOf("incidents/i/a", 300<<10)),
			outbound.BundleLimits{MaxFrameBytes: 1024},
		)
		require.ErrorIs(t, err, bundle.ErrTooLarge)
	})

	t.Run("a bundle that expands beyond the size limit", func(t *testing.T) {
		t.Parallel()

		// Highly compressible content: a few hundred KiB on the wire, far more once expanded.
		bomb := write(t, true, nil, blobOf("incidents/i/zeros", 64<<20))
		require.Less(t, len(bomb), 2<<20)

		_, err := read(bomb, outbound.BundleLimits{MaxBytes: 1 << 20})
		require.ErrorIs(t, err, bundle.ErrTooLarge)
	})
}

func TestReader_StopsWhenTheHandlerFails(t *testing.T) {
	t.Parallel()

	failing := &failingHandler{}
	err := bundle.Codec{}.NewReader(bytes.NewReader(write(t, false, sampleEvents())), outbound.BundleLimits{}).
		Read(failing)

	require.ErrorIs(t, err, errHandler)
}

var errHandler = fmt.Errorf("handler failed")

type failingHandler struct{ collector }

func (f *failingHandler) Events([]eventsourcing.Event) error { return errHandler }

func TestReader_ABlobTheHandlerDoesNotReadIsSkipped(t *testing.T) {
	t.Parallel()

	data := write(t, false, sampleEvents(), blobOf("incidents/i/a", 600<<10), blobOf("incidents/i/b", 10))

	h := &skippingHandler{collector: *newCollector()}
	require.NoError(t, bundle.Codec{}.NewReader(bytes.NewReader(data), outbound.BundleLimits{}).Read(h))

	assert.Equal(t, []string{"incidents/i/a", "incidents/i/b"}, h.seen)
	assert.EqualValues(t, 2, h.trailer.BlobCount)
}

type skippingHandler struct {
	collector
	seen []string
}

func (s *skippingHandler) Blob(meta outbound.BundleBlob, _ io.Reader) error {
	s.seen = append(s.seen, meta.StorageKey)

	return nil
}

func FuzzBundleReader(f *testing.F) {
	for _, compress := range []bool{false, true} {
		var buf bytes.Buffer

		w, _ := bundle.Codec{}.NewWriter(&buf, compress)
		_ = w.WriteHeader(header())
		_ = w.WriteEvents(sampleEvents())

		blob := blobOf("incidents/i/a", 1000)
		blob.meta.SHA256 = sha256Hex(blob.data)
		_ = w.WriteBlob(blob.meta, bytes.NewReader(blob.data))
		_ = w.Close()

		f.Add(buf.Bytes())
	}

	f.Add([]byte(""))
	f.Add([]byte("SITREPB"))
	f.Add([]byte("SITREPB\x00"))
	f.Add([]byte("SITREPB\x01garbage"))
	f.Add([]byte("PK\x03\x04"))

	limits := outbound.BundleLimits{MaxFrameBytes: 1 << 16, MaxEvents: 1000, MaxBytes: 1 << 22}

	f.Fuzz(func(_ *testing.T, data []byte) {
		// The only requirement is that an arbitrary file never panics or hangs.
		_ = bundle.Codec{}.NewReader(bytes.NewReader(data), limits).Read(newCollector())
	})
}
