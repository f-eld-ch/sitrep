package cli

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSignalDisabled(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"unset", "", false},
		{"none", "none", true},
		{"none mixed case and spaces", "  None ", true},
		{"otlp", "otlp", false},
		{"unsupported falls back to otlp", "console", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OTEL_LOGS_EXPORTER", tt.value)
			assert.Equal(t, tt.want, signalDisabled(context.Background(), signalLogs))
		})
	}
}

func TestResolveEndpoint(t *testing.T) {
	prev := OtelEndpoint

	t.Cleanup(func() { OtelEndpoint = prev })

	const generic, logs = "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT"

	t.Run("build default when nothing is set", func(t *testing.T) {
		OtelEndpoint = "https://telemetry.sitrep.ch/"

		t.Setenv(generic, "")
		t.Setenv(logs, "")

		url, ok := resolveEndpoint(signalTraces)
		assert.True(t, ok)
		assert.Equal(t, "https://telemetry.sitrep.ch/v1/traces", url)
	})

	t.Run("generic variable wins, the exporter reads it", func(t *testing.T) {
		OtelEndpoint = "https://telemetry.sitrep.ch"

		t.Setenv(generic, "https://apm.example.com")
		t.Setenv(logs, "")

		url, ok := resolveEndpoint(signalMetrics)
		assert.True(t, ok)
		assert.Empty(t, url)
	})

	t.Run("signal specific variable only affects its signal", func(t *testing.T) {
		OtelEndpoint = "https://telemetry.sitrep.ch"

		t.Setenv(generic, "")
		t.Setenv(logs, "https://logs.example.com/v1/logs")

		url, ok := resolveEndpoint(signalLogs)
		assert.True(t, ok)
		assert.Empty(t, url)

		url, ok = resolveEndpoint(signalTraces)
		assert.True(t, ok)
		assert.Equal(t, "https://telemetry.sitrep.ch/v1/traces", url)
	})

	t.Run("nothing configured", func(t *testing.T) {
		OtelEndpoint = ""

		t.Setenv(generic, "")
		t.Setenv(logs, "")

		_, ok := resolveEndpoint(signalTraces)
		assert.False(t, ok)
	})
}
