package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseXIDCheckMode(t *testing.T) {
	for _, mode := range []xidCheckMode{xidCheckFail, xidCheckWarn, xidCheckOff} {
		got, err := parseXIDCheckMode(string(mode))
		require.NoError(t, err)
		assert.Equal(t, mode, got)
	}

	_, err := parseXIDCheckMode("sometimes")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "event-store.xid-check")

	_, err = parseXIDCheckMode("")
	require.Error(t, err, "the option has a default, an empty value is a mistake")
}

func TestServeOptions_XIDCheckDefaultsToWarn(t *testing.T) {
	var found bool

	for _, o := range serveConfigOptions {
		if o.name == "event-store.xid-check" {
			found = true

			assert.Equal(t, "warn", o.value)
		}
	}

	assert.True(t, found, "the option is registered")
}
