package staging_test

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/staging"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

func newStore(t *testing.T) (*staging.Store, outbound.ImportManifest) {
	t.Helper()

	s, err := staging.New(t.TempDir())
	require.NoError(t, err)

	m := outbound.ImportManifest{
		ID:        uuid.New(),
		Owner:     "alice",
		State:     outbound.ImportUploading,
		CreatedAt: time.Now().UTC(),
	}
	require.NoError(t, s.Create(t.Context(), m))

	return s, m
}

func TestAppendResumesOnlyAtTheCurrentSize(t *testing.T) {
	t.Parallel()

	s, m := newStore(t)

	size, err := s.Append(t.Context(), m.ID, 0, bytes.NewReader([]byte("hello ")), 0)
	require.NoError(t, err)
	assert.EqualValues(t, 6, size)

	_, err = s.Append(t.Context(), m.ID, 0, bytes.NewReader([]byte("again")), 0)

	var off outbound.StagingOffsetError

	require.ErrorAs(t, err, &off)
	assert.EqualValues(t, 6, off.Size, "the error tells the client where to resume")

	size, err = s.Append(t.Context(), m.ID, 6, bytes.NewReader([]byte("world")), 0)
	require.NoError(t, err)
	assert.EqualValues(t, 11, size)

	r, err := s.Open(t.Context(), m.ID)
	require.NoError(t, err)

	defer func() { _ = r.Close() }()

	got, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(got))
}

func TestAppendRefusesAndTrimsBeyondTheLimit(t *testing.T) {
	t.Parallel()

	s, m := newStore(t)

	_, err := s.Append(t.Context(), m.ID, 0, bytes.NewReader([]byte("12345")), 8)
	require.NoError(t, err)

	_, err = s.Append(t.Context(), m.ID, 5, bytes.NewReader([]byte("67890")), 8)
	require.ErrorIs(t, err, outbound.ErrStagingTooLarge)

	_, err = s.Append(t.Context(), m.ID, 5, bytes.NewReader([]byte("678")), 8)
	require.NoError(t, err, "the file was cut back to the last good size")
}

func TestManifestRoundTripListAndDelete(t *testing.T) {
	t.Parallel()

	s, m := newStore(t)
	m.State = outbound.ImportReady
	m.Preview = &outbound.ImportPreviewData{IncidentName: "Übung", Messages: 3}
	require.NoError(t, s.Save(t.Context(), m))

	got, err := s.Load(t.Context(), m.ID)
	require.NoError(t, err)
	assert.Equal(t, outbound.ImportReady, got.State)
	assert.Equal(t, "Übung", got.Preview.IncidentName)

	list, err := s.List(t.Context())
	require.NoError(t, err)
	assert.Len(t, list, 1)

	require.NoError(t, s.RemoveFile(t.Context(), m.ID))
	_, err = s.Open(t.Context(), m.ID)
	require.ErrorIs(t, err, shared.ErrNotFound)

	_, err = s.Load(t.Context(), m.ID)
	require.NoError(t, err, "the manifest outlives the file")

	require.NoError(t, s.Delete(t.Context(), m.ID))
	_, err = s.Load(t.Context(), m.ID)
	require.ErrorIs(t, err, shared.ErrNotFound)
}

func TestUnknownUploadIsNotFound(t *testing.T) {
	t.Parallel()

	s, _ := newStore(t)

	_, err := s.Append(t.Context(), uuid.New(), 0, bytes.NewReader(nil), 0)
	require.ErrorIs(t, err, shared.ErrNotFound)
}
