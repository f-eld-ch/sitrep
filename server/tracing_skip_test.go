package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSkipTracing(t *testing.T) {
	tests := []struct {
		name    string
		route   string
		urlPath string
		skipped bool
	}{
		{"health", "/health", "/health", true},
		{"liveness alias", "/ping", "/ping", true},
		{"readiness", "/ready", "/ready", true},
		{"authenticated health", "/api/v2/health", "/api/v2/health", true},
		{"static assets", "/assets/*", "/assets/index.js", true},
		{"the map page", "/map/*", "/map/1", true},
		{"graphql is traced", "/api/v2/graphql", "/api/v2/graphql", false},
		{"version is traced", "/version", "/version", false},
		{"the sign in is traced", "/oauth2/sign_in", "/oauth2/sign_in", false},
		{"a path that only starts like a probe is traced", "/healthy", "/healthy", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.skipped, skipTracing(tt.route, tt.urlPath))
		})
	}
}
