package keydirectory_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/keydirectory"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

const set = `{"keys":[{"kty":"OKP","crv":"Ed25519","kid":"kid-1","alg":"EdDSA","use":"sig","x":"eA"},
	{"kty":"OKP","crv":"X25519","kid":"kid-x","x":"eQ"}]}`

func serve(t *testing.T, handler http.HandlerFunc) (host string, hits *atomic.Int32) {
	t.Helper()

	hits = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	return strings.TrimPrefix(srv.URL, "http://"), hits
}

func jwksHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/jwks.json" {
			http.NotFound(w, r)

			return
		}

		_, _ = w.Write([]byte(body))
	}
}

func TestDirectory_FindsTheKeyAndCachesIt(t *testing.T) {
	t.Parallel()

	host, hits := serve(t, jwksHandler(set))
	d := keydirectory.New(true)

	x, err := d.PublicKey(t.Context(), host, "kid-1")
	require.NoError(t, err)
	assert.Equal(t, "eA", x)

	_, err = d.PublicKey(t.Context(), host, "kid-1")
	require.NoError(t, err)
	assert.EqualValues(t, 1, hits.Load(), "the second lookup is answered from memory")
}

func TestDirectory_SaysWhenTheServerDoesNotHaveTheKey(t *testing.T) {
	t.Parallel()

	host, _ := serve(t, jwksHandler(set))
	d := keydirectory.New(true)

	_, err := d.PublicKey(t.Context(), host, "other")
	require.ErrorIs(t, err, outbound.ErrKeyNotFound)

	// A key of another kind with that ID is not a signing key we can use.
	_, err = d.PublicKey(t.Context(), host, "kid-x")
	require.ErrorIs(t, err, outbound.ErrKeyNotFound)
}

func TestDirectory_RefusesPrivateAddressesByDefault(t *testing.T) {
	t.Parallel()

	host, hits := serve(t, jwksHandler(set)) // 127.0.0.1
	d := keydirectory.New(false)

	_, err := d.PublicKey(t.Context(), host, "kid-1")
	require.ErrorIs(t, err, outbound.ErrKeyUnreachable)
	assert.Zero(t, hits.Load(), "no request reached the server")
	assert.Contains(t, err.Error(), "non-public")
}

func TestDirectory_RefusesStrangeAddresses(t *testing.T) {
	t.Parallel()

	d := keydirectory.New(true)

	for _, instance := range []string{
		"", "a/b", "user@host", "host?x=1", "host#frag", "host name", "http://host", "host\\x", "[::1",
	} {
		_, err := d.PublicKey(t.Context(), instance, "kid-1")
		require.ErrorIs(t, err, outbound.ErrKeyUnreachable, "%q", instance)
	}
}

func TestDirectory_DoesNotFollowRedirectsAndLimitsTheAnswer(t *testing.T) {
	t.Parallel()

	redirecting, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	})
	_, err := keydirectory.New(true).PublicKey(t.Context(), redirecting, "kid-1")
	require.ErrorIs(t, err, outbound.ErrKeyUnreachable)

	huge, _ := serve(t, jwksHandler(`{"keys":[],"pad":"`+strings.Repeat("x", 70<<10)+`"}`))
	_, err = keydirectory.New(true).PublicKey(t.Context(), huge, "kid-1")
	require.ErrorIs(t, err, outbound.ErrKeyUnreachable)

	garbage, _ := serve(t, jwksHandler("<html>not json</html>"))
	_, err = keydirectory.New(true).PublicKey(t.Context(), garbage, "kid-1")
	require.ErrorIs(t, err, outbound.ErrKeyUnreachable)

	failing, _ := serve(
		t,
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
	)
	_, err = keydirectory.New(true).PublicKey(t.Context(), failing, "kid-1")
	require.ErrorIs(t, err, outbound.ErrKeyUnreachable)
}
