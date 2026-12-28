package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

type fakeTransfer struct {
	write string
	err   error
	got   inbound.ExportOptions
}

func (f *fakeTransfer) ExportIncident(
	_ context.Context, _ shared.IncidentID, opts inbound.ExportOptions, w io.Writer, _ identity.Actor,
) (inbound.ExportResult, error) {
	f.got = opts

	if f.write != "" {
		if _, err := io.WriteString(w, f.write); err != nil {
			return inbound.ExportResult{}, err
		}
	}

	return inbound.ExportResult{}, f.err
}

func exportRequest(id, query string) *http.Request {
	req := httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/api/v2/incidents/"+id+"/export"+query, nil,
	)
	req.Header.Set("X-Sitrep-Upload", "1")

	return req
}

func serveExport(t *testing.T, f *fakeTransfer, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()

	srv, err := NewServer(WithApiV2(Stack{Transfer: f}))
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, req)

	return rec
}

func TestExportIncident_StreamsABundleWithDownloadHeaders(t *testing.T) {
	id := uuid.NewString()
	f := &fakeTransfer{write: "bundle-bytes"}

	rec := serveExport(t, f, exportRequest(id, "?attachments=true"))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "bundle-bytes", rec.Body.String())
	assert.Equal(t, bundleContentType, rec.Header().Get("Content-Type"))
	assert.Contains(t, rec.Header().Get("Content-Disposition"), "incident-"+id+".sitrep")
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	assert.True(t, f.got.WithAttachments)
}

func TestExportIncident_RequiresTheCSRFHeader(t *testing.T) {
	f := &fakeTransfer{write: "bundle-bytes"}
	req := exportRequest(uuid.NewString(), "?attachments=true")
	req.Header.Del("X-Sitrep-Upload")

	rec := serveExport(t, f, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.NotContains(t, rec.Body.String(), "bundle-bytes")
	assert.False(t, f.got.WithAttachments, "the export must not run without the header")
}

func TestExportIncident_RejectsBadInput(t *testing.T) {
	assert.Equal(t, http.StatusBadRequest,
		serveExport(t, &fakeTransfer{}, exportRequest("nope", "")).Code)
	assert.Equal(t, http.StatusBadRequest,
		serveExport(t, &fakeTransfer{}, exportRequest(uuid.NewString(), "?attachments=maybe")).Code)
}

func TestExportIncident_MapsErrorsBeforeTheFirstByte(t *testing.T) {
	cases := map[string]struct {
		err  error
		want int
	}{
		"forbidden":     {shared.ErrForbidden, http.StatusForbidden},
		"not found":     {shared.ErrNotFound, http.StatusNotFound},
		"not supported": {shared.ErrNotSupported, http.StatusNotImplemented},
		"unexpected":    {errors.New("boom"), http.StatusInternalServerError},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := serveExport(t, &fakeTransfer{err: tc.err}, exportRequest(uuid.NewString(), ""))
			assert.Equal(t, tc.want, rec.Code)
		})
	}
}

func TestExportIncident_AbortsAFailureAfterStreamingStarted(t *testing.T) {
	f := &fakeTransfer{write: "partial", err: errors.New("disk gone")}

	assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
		srv, err := NewServer(WithApiV2(Stack{Transfer: f}))
		require.NoError(t, err)
		srv.router.ServeHTTP(httptest.NewRecorder(), exportRequest(uuid.NewString(), ""))
	})
}

type fakeImports struct {
	inbound.ImportService
	size   int64
	err    error
	offset int64
	body   string
}

func (f *fakeImports) AppendImportChunk(
	_ context.Context, _ uuid.UUID, offset int64, r io.Reader, _ identity.Actor,
) (int64, error) {
	f.offset = offset
	b, _ := io.ReadAll(r)
	f.body = string(b)

	return f.size, f.err
}

func uploadChunk(t *testing.T, f *fakeImports, id, query string, csrf bool) *httptest.ResponseRecorder {
	t.Helper()

	srv, err := NewServer(WithApiV2(Stack{Imports: f}))
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(
		context.Background(), http.MethodPut, "/api/v2/incidents/import/"+id+query, strings.NewReader("chunk"),
	)
	if csrf {
		req.Header.Set("X-Sitrep-Upload", "1")
	}

	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, req)

	return rec
}

func TestUploadImportChunk(t *testing.T) {
	id := uuid.NewString()

	t.Run("appends the body at the offset", func(t *testing.T) {
		f := &fakeImports{size: 15}
		rec := uploadChunk(t, f, id, "?offset=10", true)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"size":15}`, rec.Body.String())
		assert.EqualValues(t, 10, f.offset)
		assert.Equal(t, "chunk", f.body)
	})

	t.Run("needs the CSRF header", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, uploadChunk(t, &fakeImports{}, id, "?offset=0", false).Code)
	})

	t.Run("rejects a bad id or offset", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, uploadChunk(t, &fakeImports{}, "nope", "?offset=0", true).Code)
		assert.Equal(t, http.StatusBadRequest, uploadChunk(t, &fakeImports{}, id, "?offset=-1", true).Code)
		assert.Equal(t, http.StatusBadRequest, uploadChunk(t, &fakeImports{}, id, "", true).Code)
	})

	t.Run("a chunk at the wrong offset says where to resume", func(t *testing.T) {
		f := &fakeImports{err: outbound.StagingOffsetError{Size: 42}}
		rec := uploadChunk(t, f, id, "?offset=0", true)

		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Contains(t, rec.Body.String(), `"size":42`)
	})

	t.Run("maps the other errors", func(t *testing.T) {
		cases := map[string]struct {
			err  error
			want int
		}{
			"too large": {outbound.ErrStagingTooLarge, http.StatusRequestEntityTooLarge},
			"forbidden": {shared.ErrForbidden, http.StatusForbidden},
			"not found": {shared.ErrNotFound, http.StatusNotFound},
			"conflict":  {shared.ErrConflict, http.StatusConflict},
		}

		for name, tc := range cases {
			assert.Equal(t, tc.want, uploadChunk(t, &fakeImports{err: tc.err}, id, "?offset=0", true).Code, name)
		}
	})
}
