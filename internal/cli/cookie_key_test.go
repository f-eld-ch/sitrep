package cli

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer

	old := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	return &buf
}

func TestSessionKey_WarnsWhenTheCookieKeyIsNotSet(t *testing.T) {
	logs := captureLog(t)

	v := viper.New()

	first := sessionKey(t.Context(), v)
	second := sessionKey(t.Context(), v)

	assert.Contains(t, logs.String(), "cookie-key is not set")
	assert.Contains(t, logs.String(), "level=WARN")
	assert.Len(t, first, 32)
	assert.NotEqual(t, first, second, "a missing cookie-key gives a different random key each time")
}

func TestSessionKey_IsStableAndQuietWhenTheCookieKeyIsSet(t *testing.T) {
	logs := captureLog(t)

	v := viper.New()
	v.Set("cookie-key", "0123456789abcdef0123456789abcdef")

	first := sessionKey(t.Context(), v)
	second := sessionKey(t.Context(), v)

	assert.Equal(t, first, second)
	assert.Equal(t, deriveCookieKey("0123456789abcdef0123456789abcdef"), first)
	assert.Empty(t, logs.String())
}
