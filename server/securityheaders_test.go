package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveWithSecurityHeaders(t *testing.T, opts securityHeaderOptions, path string) *httptest.ResponseRecorder {
	t.Helper()

	e := echo.New()
	e.Use(securityHeadersMiddleware(opts))
	e.GET("/page", func(c *echo.Context) error { return c.HTML(http.StatusOK, "<html></html>") })
	e.GET("/data", func(c *echo.Context) error { return c.JSON(http.StatusOK, map[string]string{"a": "b"}) })
	e.GET("/file", func(c *echo.Context) error { return c.Blob(http.StatusOK, "application/pdf", []byte("%PDF")) })
	e.GET(playgroundPath, func(c *echo.Context) error { return c.HTML(http.StatusOK, "<html></html>") })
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
	csp := serveWithSecurityHeaders(t, securityHeaderOptions{}, "/page").Header().Get("Content-Security-Policy")

	assert.Equal(t, pagePolicy(false), csp)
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

func TestSecurityHeaders_PlainHTTPAllowsHTTPMapServers(t *testing.T) {
	csp := serveWithSecurityHeaders(t, securityHeaderOptions{plainHTTP: true}, "/page").
		Header().Get("Content-Security-Policy")

	assert.Equal(t, pagePolicy(true), csp)
	assert.Contains(t, csp, "https://* http://*; style-src")
	assert.Contains(t, csp, "https://* http://*; object-src")
	assert.NotContains(t, csp, "ws://")
}

func TestSecurityHeaders_JSONGetsTheDataPolicy(t *testing.T) {
	assert.Equal(t, dataPolicy,
		serveWithSecurityHeaders(t, securityHeaderOptions{}, "/data").Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_OtherResponsesAreLeftAlone(t *testing.T) {
	assert.Empty(
		t,
		serveWithSecurityHeaders(t, securityHeaderOptions{}, "/file").Header().Get("Content-Security-Policy"),
	)
}

func TestSecurityHeaders_LeavesTheGraphQLPlaygroundAlone(t *testing.T) {
	assert.Empty(t,
		serveWithSecurityHeaders(t, securityHeaderOptions{}, playgroundPath).Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_KeepsAPolicyAHandlerSet(t *testing.T) {
	assert.Equal(t, "default-src 'none'; sandbox",
		serveWithSecurityHeaders(t, securityHeaderOptions{}, "/own").Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_HSTSIsOptIn(t *testing.T) {
	off := securityHeaderOptions{}
	on := securityHeaderOptions{hsts: true}

	assert.Empty(t, serveWithSecurityHeaders(t, off, "/data").Header().Get("Strict-Transport-Security"))
	assert.Equal(
		t,
		"max-age=31536000",
		serveWithSecurityHeaders(t, on, "/data").Header().Get("Strict-Transport-Security"),
	)
	assert.Equal(
		t,
		"max-age=31536000",
		serveWithSecurityHeaders(t, on, "/file").Header().Get("Strict-Transport-Security"),
	)
}

// The UI document is answered by the static middleware: from the file for "/", and from the HTML5
// fallback for a client-side route the backend does not know. Both must carry the page policy.
func TestSecurityHeaders_UIDocumentThroughTheRealMiddlewareChain(t *testing.T) {
	ui := fstest.MapFS{
		"build/index.html":    {Data: []byte("<!doctype html><title>SitRep</title>")},
		"build/assets/app.js": {Data: []byte("console.log(1)")},
	}

	srv, err := NewServer(WithUIAssets(ui, "build/"))
	require.NoError(t, err)

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		return rec
	}

	for _, path := range []string{"/", "/index.html", "/incident/42/map", "/some/unknown/route"} {
		t.Run(path, func(t *testing.T) {
			rec := get(path)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), "text/html")
			assert.Equal(t, pagePolicy(false), rec.Header().Get("Content-Security-Policy"))
		})
	}

	t.Run("an asset gets no policy", func(t *testing.T) {
		rec := get("/assets/app.js")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("Content-Security-Policy"))
	})
}
