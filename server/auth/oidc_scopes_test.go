package auth

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseScopes(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{"empty is the default", "", []string{"openid", "profile", "email", "offline_access"}},
		{"blank is the default", "  \t", []string{"openid", "profile", "email", "offline_access"}},
		{"spaces", "openid profile email", []string{"openid", "profile", "email"}},
		{"commas", "openid,profile,email", []string{"openid", "profile", "email"}},
		{"commas and spaces", "openid, profile ,  email", []string{"openid", "profile", "email"}},
		{"duplicates are dropped", "openid email openid email", []string{"openid", "email"}},
		{"extra scope", "openid groups", []string{"openid", "groups"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseScopes(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseScopesRequiresOpenID(t *testing.T) {
	_, err := ParseScopes("profile email")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "openid")
}

func TestDefaultScopesAreTheCurrentBehaviour(t *testing.T) {
	got, err := ParseScopes(DefaultOIDCScopes)
	require.NoError(t, err)
	assert.Equal(t, []string{"openid", "profile", "email", "offline_access"}, got)
}

func signInScope(t *testing.T, o *OIDCClient) string {
	t.Helper()

	rec := do(t, o.SignInHandler, "/oauth2/sign_in")
	require.Equal(t, http.StatusFound, rec.Code)

	loc, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)

	return loc.Query().Get("scope")
}

func TestSignInRequestsTheConfiguredScopes(t *testing.T) {
	p := newFakeProvider(t)

	o, err := NewOIDC(context.Background(), p.srv.URL, testClientID, testClientSecret, testRedirectURI, testCookieKey,
		WithScopes([]string{"openid", "profile", "email"}))
	require.NoError(t, err)

	scope := signInScope(t, o)
	assert.Equal(t, "openid profile email", scope)
	assert.NotContains(t, scope, "offline_access")
}

func TestSignInWithEmptyScopesKeepsTheDefault(t *testing.T) {
	p := newFakeProvider(t)

	o, err := NewOIDC(context.Background(), p.srv.URL, testClientID, testClientSecret, testRedirectURI, testCookieKey,
		WithScopes(nil))
	require.NoError(t, err)

	assert.Equal(t, "openid profile email offline_access", signInScope(t, o))
}
