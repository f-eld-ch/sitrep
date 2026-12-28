package cli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInstanceName(t *testing.T) {
	t.Parallel()

	host, _ := os.Hostname()

	cases := map[string]string{
		"https://sitrep.example.ch":      "sitrep.example.ch",
		"https://sitrep.example.ch/":     "sitrep.example.ch",
		"http://localhost:4180":          "localhost:4180",
		"  https://kanton.sitrep.ch/app": "kanton.sitrep.ch",
		"":                               host,
		"sitrep.example.ch":              host, // no scheme: not an address
		"ftp://sitrep.example.ch":        host,
	}

	for raw, want := range cases {
		assert.Equal(t, want, instanceName(raw), raw)
	}
}
