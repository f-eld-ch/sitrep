package server

import (
	"mime"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

// Hosts that the UI is built to contact. Keep them in step with the UI: a host that changes there
// but not here stays hidden behind the https wildcard in pagePolicy until that is narrowed.
const (
	// mapHosts serve the map layers the UI offers by default: the swisstopo WMS and WMTS, and the
	// hazard-map WMS (ui/src/views/map/LayerContext.tsx, ui/src/assets/map/styles).
	mapHosts = "https://wms.geo.admin.ch https://wmts.geo.admin.ch https://geodienste.sitrep.ch"
	// searchHost answers the location search (ui/src/views/map/controls/locationSearch.ts).
	searchHost = "https://api3.geo.admin.ch"
	// flagHost is the feature-flag service (ui/src/FeatureFlags.tsx).
	flagHost = "https://flipt.sitrep.ch"
)

// playgroundPath is the GraphQL playground, served only when introspection is on. It loads its
// scripts and styles from a CDN and starts with an inline script, so the page policy does not fit it.
const playgroundPath = "/api/v2/graphql/play"

// pagePolicy returns the Content-Security-Policy of the UI document. It is sent as an HTTP header,
// which, unlike a <meta> tag, can also carry frame-ancestors.
//
// img-src and connect-src allow any https origin because users can add their own map servers
// (WMS, WMTS). Plain http and ws are left out: a page served over https cannot use them anyway
// (mixed content), and the session cookie is Secure. A deployment that is itself served over http
// (local use, or a public-url that is http) has no mixed content, so plainHTTP allows http map
// servers there.
//
// The hosts the UI itself is built to contact are named as well. The https wildcard covers them
// today; naming them keeps the dependencies visible and keeps them allowed if the wildcard is ever
// narrowed.
func pagePolicy(plainHTTP bool) string {
	plain := ""
	if plainHTTP {
		plain = " http://*"
	}

	return "default-src 'self'; " +
		"img-src 'self' blob: data: " + mapHosts + " https://*" + plain + "; " +
		"style-src 'self' 'unsafe-inline'; " +
		"style-src-attr 'self' 'unsafe-inline'; " +
		"child-src 'none'; " +
		"worker-src 'self' blob:; " +
		"script-src 'self' 'wasm-unsafe-eval'; " +
		"connect-src 'self' data: blob: " + mapHosts + " " + searchHost + " " + flagHost + " https://*" + plain + "; " +
		"object-src 'none'; " +
		"base-uri 'self'; " +
		"form-action 'self'; " +
		"frame-ancestors 'self'"
}

// dataPolicy is the Content-Security-Policy of JSON responses (GraphQL, the REST endpoints). They
// are not documents, so nothing may load from them and they may not be framed.
const dataPolicy = "default-src 'none'; frame-ancestors 'none'"

// hstsMaxAge is how long a browser keeps using https only. It covers the host alone: neither
// includeSubDomains nor preload is sent, because both reach beyond this server.
const hstsMaxAge = 365 * 24 * time.Hour

// securityHeaderOptions selects what securityHeadersMiddleware adds.
type securityHeaderOptions struct {
	// hsts sends Strict-Transport-Security.
	hsts bool
	// plainHTTP allows http map servers in the page policy, for deployments served over http.
	plainHTTP bool
}

// isJSONContentType reports whether a Content-Type header names JSON: application/json, or a
// structured-syntax type such as application/graphql-response+json, which the GraphQL transport
// answers with when the client asks for it.
func isJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}

	return mediaType == "application/json" ||
		(strings.HasPrefix(mediaType, "application/") && strings.HasSuffix(mediaType, "+json"))
}

// securityHeadersMiddleware sets the Content-Security-Policy by what is answered, and
// Strict-Transport-Security when asked to. Only the UI document and JSON responses get a policy.
// Attachments, exports and tiles are left alone: a policy on a PDF can stop the browser's own
// viewer, and those responses already carry nosniff and a fixed content type. So is the GraphQL
// playground document, which cannot run under the page policy; the JSON the playground route
// answers with (a 401, say) gets the data policy like any other.
func securityHeadersMiddleware(opts securityHeaderOptions) echo.MiddlewareFunc {
	hstsValue := "max-age=" + strconv.FormatInt(int64(hstsMaxAge/time.Second), 10)
	page := pagePolicy(opts.plainHTTP)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			resp, err := echo.UnwrapResponse(c.Response())
			if err != nil {
				return next(c)
			}

			resp.Before(func() {
				h := resp.Header()

				if opts.hsts {
					h.Set("Strict-Transport-Security", hstsValue)
				}

				if h.Get("Content-Security-Policy") != "" {
					return
				}

				contentType := h.Get(echo.HeaderContentType)

				switch {
				case strings.HasPrefix(contentType, "text/html"):
					// Only the playground document is exempt, and by the route that matched, not
					// the URL: without introspection there is no playground route, and the SPA
					// fallback answers that URL with the UI document, which needs its policy.
					if c.Path() == playgroundPath {
						return
					}

					h.Set("Content-Security-Policy", page)
				case isJSONContentType(contentType):
					h.Set("Content-Security-Policy", dataPolicy)
				}
			})

			return next(c)
		}
	}
}
