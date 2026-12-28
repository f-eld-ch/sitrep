package server

import (
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

// Hosts that the UI is built to contact.
const (
	// mapHosts serve the map layers the UI offers by default: the swisstopo WMS and WMTS, and the
	// hazard-map WMS (ui/src/views/map/LayerContext.tsx, ui/src/assets/map/styles).
	mapHosts = "https://wms.geo.admin.ch https://wmts.geo.admin.ch https://geodienste.sitrep.ch"
	// searchHost answers the location search (ui/src/views/map/controls/locationSearch.ts).
	searchHost = "https://api3.geo.admin.ch"
	// flagHost is the feature-flag service (ui/src/FeatureFlags.tsx).
	flagHost = "https://flipt.sitrep.ch"
)

// pagePolicy is the Content-Security-Policy of the UI document. It is sent as an HTTP header, which,
// unlike a <meta> tag, can also carry frame-ancestors.
//
// img-src and connect-src allow any https origin because map layers (WMS, WMTS) are configured by
// users. Plain http and ws are left out on purpose: a page served over https cannot use them anyway
// (mixed content), and the session cookie is Secure.
//
// The hosts the UI itself is built to contact are named as well: the WMS and WMTS servers it offers
// by default and its location search (ui/src/views/map), and the feature-flag service
// (ui/src/FeatureFlags.tsx). The https wildcard covers them today; naming them keeps the
// dependencies visible and keeps them allowed if the wildcard is ever narrowed.
const pagePolicy = "default-src 'self'; " +
	"img-src 'self' blob: data: " + mapHosts + " https://*; " +
	"style-src 'self' 'unsafe-inline'; " +
	"style-src-attr 'self' 'unsafe-inline'; " +
	"child-src 'none'; " +
	"worker-src 'self' blob:; " +
	"script-src 'self' 'wasm-unsafe-eval'; " +
	"connect-src 'self' data: blob: " + mapHosts + " " + searchHost + " " + flagHost + " https://*; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"form-action 'self'; " +
	"frame-ancestors 'self'"

// dataPolicy is the Content-Security-Policy of JSON responses (GraphQL, the REST endpoints). They
// are not documents, so nothing may load from them and they may not be framed.
const dataPolicy = "default-src 'none'; frame-ancestors 'none'"

// hstsMaxAge is how long a browser keeps using https only. It covers the host alone: neither
// includeSubDomains nor preload is sent, because both reach beyond this server.
const hstsMaxAge = 365 * 24 * time.Hour

// securityHeadersMiddleware sets the Content-Security-Policy by what is answered, and
// Strict-Transport-Security when hsts is true. Only the UI document and JSON responses get a
// policy. Attachments, exports and tiles are left alone: a policy on a PDF can stop the browser's
// own viewer, and those responses already carry nosniff and a fixed content type.
func securityHeadersMiddleware(hsts bool) echo.MiddlewareFunc {
	hstsValue := "max-age=" + strconv.FormatInt(int64(hstsMaxAge/time.Second), 10)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			resp, err := echo.UnwrapResponse(c.Response())
			if err != nil {
				return next(c)
			}

			resp.Before(func() {
				h := resp.Header()

				if hsts {
					h.Set("Strict-Transport-Security", hstsValue)
				}

				if h.Get("Content-Security-Policy") != "" {
					return
				}

				switch contentType := h.Get(echo.HeaderContentType); {
				case strings.HasPrefix(contentType, "text/html"):
					h.Set("Content-Security-Policy", pagePolicy)
				case strings.HasPrefix(contentType, "application/json"):
					h.Set("Content-Security-Policy", dataPolicy)
				}
			})

			return next(c)
		}
	}
}
