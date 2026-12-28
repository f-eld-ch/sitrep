package server

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
)

// jwk is one public key in a JWK Set (RFC 7517), in the form RFC 8037 gives for Ed25519.
type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	X   string `json:"x"`
}

// WithInstanceKeys publishes the public signing keys of this server at /.well-known/jwks.json, so
// that anyone who can reach the server can verify what it signed. The endpoint needs no login: it
// only serves public keys.
func WithInstanceKeys(keys inbound.InstanceKeyService) Option {
	return func(s *Server) error {
		s.instanceKeys = keys

		return nil
	}
}

// jwks serves the JWK Set of this server.
func (s *Server) jwks(c *echo.Context) error {
	keys, err := s.instanceKeys.PublicKeys(c.Request().Context())
	if err != nil {
		slog.ErrorContext(c.Request().Context(), "jwks", slog.String("error", err.Error()))

		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	set := make([]jwk, 0, len(keys))
	for _, k := range keys {
		set = append(set, jwk{Kty: "OKP", Crv: k.Algorithm, Kid: k.KeyID, Alg: "EdDSA", Use: "sig", X: k.X})
	}

	h := c.Response().Header()
	// Short, so that a rotation reaches verifiers quickly; the keys are public, so any site may read them.
	h.Set("Cache-Control", "public, max-age=300")
	h.Set("Access-Control-Allow-Origin", "*")

	return c.JSON(http.StatusOK, map[string]any{"keys": set})
}
