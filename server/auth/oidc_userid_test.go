package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/oidc/v3/pkg/oidc"
)

func TestUserIDFrom(t *testing.T) {
	claims := func(sub string, extra map[string]any) *oidc.IDTokenClaims {
		c := &oidc.IDTokenClaims{Claims: extra}
		c.Subject = sub

		return c
	}

	tests := []struct {
		name    string
		claim   string
		claims  *oidc.IDTokenClaims
		want    string
		wantErr bool
	}{
		{"default is sub", "", claims("abc", nil), "abc", false},
		{"explicit sub", "sub", claims("abc", nil), "abc", false},
		{"missing sub", "sub", claims("", nil), "", true},
		{"custom claim", "userId", claims("abc", map[string]any{"userId": "O1559372"}), "O1559372", false},
		{"custom claim is trimmed", "userId", claims("abc", map[string]any{"userId": " O1 "}), "O1", false},
		{"numeric claim", "userId", claims("abc", map[string]any{"userId": float64(42)}), "42", false},
		{"missing claim does not fall back to sub", "userId", claims("abc", nil), "", true},
		{"empty claim", "userId", claims("abc", map[string]any{"userId": ""}), "", true},
		{
			"number beyond 2^53 is refused",
			"userId",
			claims("abc", map[string]any{"userId": float64(1 << 54)}),
			"",
			true,
		},
		{
			"2^53 is refused, 2^53+1 decodes to the same value",
			"userId",
			claims("abc", map[string]any{"userId": float64(1 << 53)}),
			"",
			true,
		},
		{
			"largest safe integer is accepted",
			"userId",
			claims("abc", map[string]any{"userId": float64(1<<53 - 1)}),
			"9007199254740991",
			false,
		},
		{"unsupported claim type", "userId", claims("abc", map[string]any{"userId": []any{"a"}}), "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := &OIDCClient{}
			o.userIDClaim = tc.claim

			got, err := o.userIDFrom(tc.claims)
			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUserIDFromParsedToken(t *testing.T) {
	// the claims map is filled when a real token payload is parsed
	claims := &oidc.IDTokenClaims{}
	payload := `{"sub":"61faff0d","userId":"O1559372"}`
	require.NoError(t, claims.UnmarshalJSON([]byte(payload)))

	o := &OIDCClient{userIDClaim: "userId"}
	got, err := o.userIDFrom(claims)
	require.NoError(t, err)
	assert.Equal(t, "O1559372", got)
}
