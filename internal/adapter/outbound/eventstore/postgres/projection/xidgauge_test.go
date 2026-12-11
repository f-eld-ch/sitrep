package projection

import (
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func collectGauges(t *testing.T, p *Projector) map[string]int64 {
	t.Helper()

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	t.Cleanup(func() { _ = provider.Shutdown(t.Context()) })

	p.registerXIDGauges(provider.Meter("test"))

	var rm metricdata.ResourceMetrics

	require.NoError(t, reader.Collect(t.Context(), &rm))

	got := map[string]int64{}

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if g, ok := m.Data.(metricdata.Gauge[int64]); ok && len(g.DataPoints) == 1 {
				got[m.Name] = g.DataPoints[0].Value
			}
		}
	}

	return got
}

func TestXIDGauges_ReportTheOffsetOnceTheOrderWasChecked(t *testing.T) {
	p := &Projector{}

	assert.Empty(t, collectGauges(t, p), "nothing is reported before the first check")

	p.xidChecked.Store(true)
	p.xidOffset.Store(1017486)
	p.xidUnreadable.Store(3)
	p.xidAhead.Store(1)
	p.xidMisordered.Store(2)

	assert.Equal(t, map[string]int64{
		"eventstore.xid_offset":         1017486,
		"eventstore.unreadable_events":  3,
		"eventstore.cursors_ahead":      1,
		"eventstore.misordered_streams": 2,
	}, collectGauges(t, p))
}
