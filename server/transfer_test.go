package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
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
	return httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/api/v2/incidents/"+id+"/export"+query, nil,
	)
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
