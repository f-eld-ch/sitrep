package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// bundleContentType is the media type of a .sitrep bundle.
const bundleContentType = "application/vnd.sitrep.bundle"

// lazyHeaderWriter sends the response headers with the first byte, so that an error found
// before anything was written can still be answered with a proper status.
type lazyHeaderWriter struct {
	c       *echo.Context
	started bool
	name    string
}

func (w *lazyHeaderWriter) Write(p []byte) (int, error) {
	if !w.started {
		w.started = true
		h := w.c.Response().Header()
		h.Set(echo.HeaderContentType, bundleContentType)
		h.Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=%q", w.name))
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		w.c.Response().WriteHeader(http.StatusOK)
	}

	return w.c.Response().Write(p)
}

// exportIncident handles GET /api/v2/incidents/:id/export?attachments=true. The bundle is
// streamed as it is produced, so memory stays flat however large the incident is.
func exportIncident(transfers inbound.TransferService) echo.HandlerFunc {
	return func(c *echo.Context) error {
		// CSRF: the export writes an audit event and costs a full scan, and a GET navigation
		// from another site carries the Lax session cookie. Requiring a custom header forces
		// a preflight on cross-origin requests, so the UI fetches the bundle instead of linking it.
		if c.Request().Header.Get("X-Sitrep-Upload") != "1" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "missing X-Sitrep-Upload header"})
		}

		actor, err := identity.ActorFrom(c.Request().Context())
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		}

		id, err := shared.ParseIncidentID(c.Param("id"))
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid incident id"})
		}

		withAttachments := false

		if v := c.QueryParam("attachments"); v != "" {
			withAttachments, err = strconv.ParseBool(v)
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid attachments flag"})
			}
		}

		w := &lazyHeaderWriter{c: c, name: "incident-" + id.String() + ".sitrep"}

		_, err = transfers.ExportIncident(
			c.Request().Context(), id, inbound.ExportOptions{WithAttachments: withAttachments}, w, actor,
		)
		if err != nil {
			if w.started {
				// The status is sent already: abort the connection so the client sees a broken
				// download instead of a bundle that looks complete.
				slog.ErrorContext(c.Request().Context(), "export failed after streaming started",
					slog.String("incident_id", id.String()), slog.String("error", err.Error()))

				panic(http.ErrAbortHandler)
			}

			return transferErrorToHTTP(c, err)
		}

		return nil
	}
}

// transferErrorToHTTP maps domain errors of an export to HTTP status codes.
func transferErrorToHTTP(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, shared.ErrNotSupported):
		return c.JSON(http.StatusNotImplemented, map[string]string{"error": err.Error()})
	case errors.Is(err, shared.ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": "incident not found"})
	case errors.Is(err, shared.ErrForbidden):
		return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
	case errors.Is(err, shared.ErrInvalidInput):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		slog.ErrorContext(c.Request().Context(), "export handler error", slog.String("error", err.Error()))

		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}

var _ io.Writer = (*lazyHeaderWriter)(nil)

// maxImportChunk bounds one upload request. Clients send smaller chunks, so a proxy with a body
// limit (the example ingress allows 30m) accepts them.
const maxImportChunk = 32 << 20

// uploadImportChunk handles PUT /api/v2/incidents/import/:id?offset=N, which appends the body to
// an upload. A client resumes after an interruption by asking for the size (GET) and continuing
// from there; a chunk at the wrong offset is answered with 409 and the current size.
func uploadImportChunk(imports inbound.ImportService) echo.HandlerFunc {
	return func(c *echo.Context) error {
		// CSRF: requiring a custom header forces a preflight on cross-origin requests.
		if c.Request().Header.Get("X-Sitrep-Upload") != "1" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "missing X-Sitrep-Upload header"})
		}

		actor, err := identity.ActorFrom(c.Request().Context())
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		}

		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid import id"})
		}

		offset, err := strconv.ParseInt(c.QueryParam("offset"), 10, 64)
		if err != nil || offset < 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid offset"})
		}

		body := http.MaxBytesReader(c.Response(), c.Request().Body, maxImportChunk)

		size, err := imports.AppendImportChunk(c.Request().Context(), id, offset, body, actor)
		if err != nil {
			return importErrorToHTTP(c, err)
		}

		return c.JSON(http.StatusOK, map[string]int64{"size": size})
	}
}

func importErrorToHTTP(c *echo.Context, err error) error {
	if off, ok := errors.AsType[outbound.StagingOffsetError](err); ok {
		return c.JSON(http.StatusConflict, map[string]any{"error": off.Error(), "size": off.Size})
	}

	var tooBig *http.MaxBytesError

	switch {
	case errors.Is(err, outbound.ErrStagingTooLarge), errors.As(err, &tooBig):
		return c.JSON(http.StatusRequestEntityTooLarge, map[string]string{"error": "upload is too large"})
	case errors.Is(err, shared.ErrConflict):
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		return transferErrorToHTTP(c, err)
	}
}
