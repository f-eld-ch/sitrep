package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
)

type fakeKeys struct {
	inbound.InstanceKeyService
	keys []inbound.PublicKey
	err  error
}

func (f fakeKeys) PublicKeys(context.Context) ([]inbound.PublicKey, error) { return f.keys, f.err }

func getJWKS(t *testing.T, keys inbound.InstanceKeyService) *httptest.ResponseRecorder {
	t.Helper()

	opts := []Option{}
	if keys != nil {
		opts = append(opts, WithInstanceKeys(keys))
	}

	srv, err := NewServer(opts...)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/.well-known/jwks.json", nil,
	))

	return rec
}

func TestJWKS_PublishesThePublicKeysWithoutLogin(t *testing.T) {
	rec := getJWKS(t, fakeKeys{keys: []inbound.PublicKey{
		{KeyID: "kid-new", Algorithm: "Ed25519", X: "eA", Active: true},
		{KeyID: "kid-old", Algorithm: "Ed25519", X: "eQ"},
	}})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"keys":[
		{"kty":"OKP","crv":"Ed25519","kid":"kid-new","alg":"EdDSA","use":"sig","x":"eA"},
		{"kty":"OKP","crv":"Ed25519","kid":"kid-old","alg":"EdDSA","use":"sig","x":"eQ"}]}`, rec.Body.String())
	assert.Contains(t, rec.Header().Get("Cache-Control"), "max-age=300")
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
}

func TestJWKS_IsAnEmptySetBeforeTheFirstKey(t *testing.T) {
	rec := getJWKS(t, fakeKeys{})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"keys":[]}`, rec.Body.String())
}

func TestJWKS_ReportsAFailureWithoutDetails(t *testing.T) {
	rec := getJWKS(t, fakeKeys{err: errors.New("database down")})

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "database down")
}

func TestJWKS_IsNotServedWhenTheServerHasNoKeys(t *testing.T) {
	rec := getJWKS(t, nil)

	// What else answers an unknown path depends on whether the UI is built (its page, or a 404); either way the
	// key set is not served.
	assert.NotContains(t, rec.Body.String(), "\"keys\"")
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
}
