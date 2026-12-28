package server

import (
	"io/fs"
	"net/http"
	"strings"

	echootel "github.com/labstack/echo-otel/v5"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/f-eld-ch/sitrep/ui"
)

// Routes registers all HTTP routes and handlers on the server's router.
func (s *Server) RegisterRoutes() {
	// static file service is handled with echo.Static middleware

	// health endpoints
	s.router.GET("/health", s.health)
	s.router.GET("/ping", s.health)
	s.router.GET("/ready", s.ready)

	// The public signing keys of this server, for verifying what it signed.
	if s.instanceKeys != nil {
		s.router.GET("/.well-known/jwks.json", s.jwks)
	}

	// Build identity. Unauthenticated like the health endpoints: it exposes nothing the
	// served asset filenames do not already reveal.
	s.router.GET("/version", s.buildInfo)

	// Removed pre-26.9.0 endpoint; see legacyGraphQLGone for why this needs its own route
	// rather than falling through to the SPA static fallback.
	s.router.Any("/v1/graphql", s.legacyGraphQLGone)
	s.router.Any("/v1/graphql/*", s.legacyGraphQLGone)

	// OIDC handlers
	oidc := s.router.Group("/oauth2")
	oidc.GET("/sign_in", s.SignInHandler)
	oidc.GET("/callback", s.CallbackHandler)
	oidc.GET("/sign_out", s.SignOutHandler)
	oidc.GET("/userinfo", s.UserInfoHandler)
}

// skipTracing reports whether a request produces no trace (and no HTTP metrics): the health,
// liveness and readiness probes, which Kubernetes calls every few seconds and which would drown
// out the real traffic, and static assets and map tiles. route is the matched route pattern,
// urlPath the requested path.
func skipTracing(route, urlPath string) bool {
	switch route {
	case "/health", "/ping", "/ready", "/api/v2/health":
		return true
	}

	return strings.HasPrefix(route, "/assets") || strings.HasPrefix(route, "/map") || isTileDataPath(urlPath)
}

func (s *Server) RegisterMiddlewares() {
	s.router.Use(middleware.Recover())
	s.router.Use(middleware.Secure())
	s.router.Use(securityHeadersMiddleware(securityHeaderOptions{hsts: s.hsts, plainHTTP: s.plainHTTP}))
	s.router.Use(middleware.RequestID())

	// CORS middleware — only installed when origins are explicitly configured.
	// When allowedOrigins is empty the browser's same-origin policy applies and
	// no Access-Control-Allow-Origin header is emitted.
	if len(s.allowedOrigins) > 0 {
		s.router.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: s.allowedOrigins,
			// AllowCredentials stays false on purpose. A request with a custom header or a JSON body
			// needs a preflight, and a credentialed preflight fails without it, so another origin
			// cannot make those requests with the session cookie (the X-Sitrep-Upload checks rely
			// on this). Simple requests are not preflighted: SameSite=Lax limits them cross-site.
			AllowMethods:  []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodOptions},
			AllowHeaders:  []string{"Content-Type", "Authorization", "X-Sitrep-Upload"},
			ExposeHeaders: []string{"Content-Length"},
		}))
	}

	s.router.Use(cacheControlMiddleWare)

	// Use the echootel middleware with options
	s.router.Use(echootel.NewMiddlewareWithConfig(echootel.Config{
		ServerName: "server",
		Skipper: func(c *echo.Context) bool {
			return skipTracing(c.Path(), c.Request().URL.Path)
		},
	}))

	// Static file serving
	var (
		uiFS   fs.FS = ui.Assets
		uiRoot       = ui.Build
	)

	if s.uiFS != nil {
		uiFS, uiRoot = s.uiFS, s.uiRoot
	}

	s.router.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		HTML5:      true,
		Root:       uiRoot,
		Filesystem: uiFS,
		Index:      "index.html",
	}))
}
