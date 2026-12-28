package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveWithSecurityHeaders(t *testing.T, hsts bool, path string) *httptest.ResponseRecorder {
	t.Helper()

	e := echo.New()
	e.Use(securityHeadersMiddleware(hsts))
	e.GET("/page", func(c *echo.Context) error { return c.HTML(http.StatusOK, "<html></html>") })
	e.GET("/data", func(c *echo.Context) error { return c.JSON(http.StatusOK, map[string]string{"a": "b"}) })
	e.GET("/file", func(c *echo.Context) error { return c.Blob(http.StatusOK, "application/pdf", []byte("%PDF")) })
	e.GET("/own", func(c *echo.Context) error {
		c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")

		return c.HTML(http.StatusOK, "<html></html>")
	})

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	require.Equal(t, http.StatusOK, rec.Code)

	return rec
}

func TestSecurityHeaders_PageGetsThePagePolicy(t *testing.T) {
	csp := serveWithSecurityHeaders(t, false, "/page").Header().Get("Content-Security-Policy")

	assert.Equal(t, pagePolicy, csp)
	assert.Contains(t, csp, "frame-ancestors 'self'")
	assert.Contains(t, csp, "base-uri 'self'")
	assert.Contains(t, csp, "form-action 'self'")
	assert.Contains(t, csp, "object-src 'none'")
	assert.Contains(t, csp, "img-src 'self' blob: data: "+
		"https://wms.geo.admin.ch https://wmts.geo.admin.ch https://geodienste.sitrep.ch https://*;")
	assert.Contains(t, csp, "connect-src 'self' data: blob: "+
		"https://wms.geo.admin.ch https://wmts.geo.admin.ch https://geodienste.sitrep.ch "+
		"https://api3.geo.admin.ch https://flipt.sitrep.ch https://*;")
	assert.NotContains(t, csp, "mapbox.com")
	assert.NotContains(t, csp, "http://")
	assert.NotContains(t, csp, "ws://")
	assert.NotContains(t, csp, "wss://")
	assert.NotContains(t, csp, "script-src-elem")
}

func TestSecurityHeaders_JSONGetsTheDataPolicy(t *testing.T) {
	assert.Equal(t, dataPolicy, serveWithSecurityHeaders(t, false, "/data").Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_OtherResponsesAreLeftAlone(t *testing.T) {
	assert.Empty(t, serveWithSecurityHeaders(t, false, "/file").Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_KeepsAPolicyAHandlerSet(t *testing.T) {
	assert.Equal(t, "default-src 'none'; sandbox",
		serveWithSecurityHeaders(t, false, "/own").Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_HSTSIsOptIn(t *testing.T) {
	assert.Empty(t, serveWithSecurityHeaders(t, false, "/data").Header().Get("Strict-Transport-Security"))
	assert.Equal(
		t,
		"max-age=31536000",
		serveWithSecurityHeaders(t, true, "/data").Header().Get("Strict-Transport-Security"),
	)
	assert.Equal(
		t,
		"max-age=31536000",
		serveWithSecurityHeaders(t, true, "/file").Header().Get("Strict-Transport-Security"),
	)
}
