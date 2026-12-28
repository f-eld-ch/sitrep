package cli

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"

	slogmulti "github.com/samber/slog-multi"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
)

func setupOpenTelemetry(ctx context.Context, disabled bool) (shutdown func(context.Context) error, err error) {
	noop := func(context.Context) error { return nil }

	if disabled {
		slog.InfoContext(ctx, "telemetry disabled, skipping OpenTelemetry setup")
		return noop, nil
	}

	// A signal is exported when the user configured an endpoint for it (OTEL_EXPORTER_OTLP_ENDPOINT or the
	// signal specific variant) or when the build carries a default (telemetry.sitrep.ch in releases).
	tracesURL, tracesOn := resolveEndpoint(signalTraces)
	metricsURL, metricsOn := resolveEndpoint(signalMetrics)
	logsURL, logsOn := resolveEndpoint(signalLogs)

	if !tracesOn && !metricsOn && !logsOn {
		slog.InfoContext(ctx, "no OTLP endpoint configured, skipping OpenTelemetry setup")
		return noop, nil
	}

	var shutdownFuncs []func(context.Context) error

	shutdown = func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}

		shutdownFuncs = nil

		return err
	}

	res, err := resource.New(
		context.Background(),
		resource.WithAttributes( // should come first, so it can be overridden by later options
			semconv.DeploymentEnvironmentNameKey.String(OtelEnvironment),
		),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithProcess(),
		resource.WithOS(),
		resource.WithOSDescription(),
		resource.WithContainer(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceName("sitrep"),
			semconv.ServiceVersion(Version),
		),
	)
	if err != nil {
		return shutdown, err
	}

	environment := OtelEnvironment

	for _, attr := range res.Attributes() {
		if attr.Key == semconv.DeploymentEnvironmentNameKey {
			environment = attr.Value.AsString()
			break
		}
	}

	slog.DebugContext(ctx, "opentelemetry configured",
		slog.String("endpoint", firstNonEmpty(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), OtelEndpoint)),
		slog.String("environment", environment),
	)

	prop := newPropagator()
	otel.SetTextMapPropagator(prop)

	// Each signal can be switched off with the standard OTEL_{TRACES,METRICS,LOGS}_EXPORTER=none.
	// All enabled signals share the same resource (service.name, service.version, ...).
	if !tracesOn || signalDisabled(ctx, signalTraces) {
		slog.InfoContext(ctx, "traces exporter disabled", slog.String("env", signalTraces.exporterEnv()))
	} else {
		tracerProvider, err := newTracerProvider(ctx, res, tracesURL)
		if err != nil {
			return shutdown, err
		}

		shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)
		otel.SetTracerProvider(tracerProvider)
	}

	if !metricsOn || signalDisabled(ctx, signalMetrics) {
		slog.InfoContext(ctx, "metrics exporter disabled", slog.String("env", signalMetrics.exporterEnv()))
	} else {
		meterProvider, err := newMeterProvider(ctx, res, metricsURL)
		if err != nil {
			return shutdown, err
		}

		shutdownFuncs = append(shutdownFuncs, meterProvider.Shutdown)
		otel.SetMeterProvider(meterProvider)

		err = runtime.Start(
			runtime.WithMinimumRefreshInterval(5*time.Second),
			runtime.WithMeterProvider(meterProvider),
		)
		if err != nil {
			return shutdown, err
		}
	}

	if !logsOn || signalDisabled(ctx, signalLogs) {
		slog.InfoContext(ctx, "logs exporter disabled", slog.String("env", signalLogs.exporterEnv()))
	} else {
		loggerProvider, err := newLoggerProvider(ctx, res, logsURL)
		if err != nil {
			return shutdown, err
		}

		shutdownFuncs = append(shutdownFuncs, loggerProvider.Shutdown)
		otel.SetLoggerProvider(loggerProvider)
	}

	return
}

// signal is one of the three OpenTelemetry signals sitrep exports.
type signal int

const (
	signalTraces signal = iota
	signalMetrics
	signalLogs
)

// path is the OTLP/HTTP URL path of the signal.
func (s signal) path() string {
	switch s {
	case signalTraces:
		return "/v1/traces"
	case signalMetrics:
		return "/v1/metrics"
	case signalLogs:
		return "/v1/logs"
	}

	return ""
}

// endpointEnv is the signal specific OTLP endpoint variable.
func (s signal) endpointEnv() string {
	switch s {
	case signalTraces:
		return "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"
	case signalMetrics:
		return "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"
	case signalLogs:
		return "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT"
	}

	return ""
}

// exporterEnv is the variable that selects the exporter of the signal (OTEL_*_EXPORTER).
func (s signal) exporterEnv() string {
	switch s {
	case signalTraces:
		return "OTEL_TRACES_EXPORTER"
	case signalMetrics:
		return "OTEL_METRICS_EXPORTER"
	case signalLogs:
		return "OTEL_LOGS_EXPORTER"
	}

	return ""
}

// resolveEndpoint decides where a signal is exported.
//
// When the user set OTEL_EXPORTER_OTLP_ENDPOINT or OTEL_EXPORTER_OTLP_<SIGNAL>_ENDPOINT, the exporter reads
// the variable itself (including the /v1/<signal> path handling), so the returned URL is empty. Otherwise the
// build-time default (OtelEndpoint, telemetry.sitrep.ch in releases) is used. The bool reports whether the
// signal has any endpoint at all.
func resolveEndpoint(s signal) (url string, configured bool) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv(s.endpointEnv()) != "" {
		return "", true
	}

	if OtelEndpoint == "" {
		return "", false
	}

	return strings.TrimRight(OtelEndpoint, "/") + s.path(), true
}

// signalDisabled reports whether the given standard OTEL_*_EXPORTER variable is set to "none".
// Other values (otlp, console, ...) are not supported and keep the OTLP/HTTP exporter.
func signalDisabled(ctx context.Context, s signal) bool {
	env := s.exporterEnv()
	v := strings.ToLower(strings.TrimSpace(os.Getenv(env)))

	switch v {
	case "":
		return false
	case "none":
		return true
	case "otlp":
		return false
	default:
		slog.WarnContext(ctx, "unsupported exporter, using otlp",
			slog.String("env", env), slog.String("value", v))

		return false
	}
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTracerProvider(ctx context.Context, res *resource.Resource, endpointURL string) (*trace.TracerProvider, error) {
	var opts []otlptracehttp.Option
	if endpointURL != "" {
		opts = append(opts, otlptracehttp.WithEndpointURL(endpointURL))
	}

	traceExporter, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return trace.NewTracerProvider(
		trace.WithResource(res),
		trace.WithBatcher(traceExporter),
	), nil
}

func newMeterProvider(ctx context.Context, res *resource.Resource, endpointURL string) (*metric.MeterProvider, error) {
	var opts []otlpmetrichttp.Option
	if endpointURL != "" {
		opts = append(opts, otlpmetrichttp.WithEndpointURL(endpointURL))
	}

	metricExporter, err := otlpmetrichttp.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(metric.NewPeriodicReader(metricExporter)),
	), nil
}

func newLoggerProvider(ctx context.Context, res *resource.Resource, endpointURL string) (*log.LoggerProvider, error) {
	var opts []otlploghttp.Option
	if endpointURL != "" {
		opts = append(opts, otlploghttp.WithEndpointURL(endpointURL))
	}

	logExporter, err := otlploghttp.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	loggerProvider := log.NewLoggerProvider(
		log.WithResource(res),
		log.WithProcessor(log.NewBatchProcessor(logExporter)),
	)

	// Debug logs go to stdout only — never to the OTLP exporter.
	minInfo := slogmulti.NewEnabledInlineMiddleware(
		func(_ context.Context, level slog.Level, next func(context.Context, slog.Level) bool) bool {
			return level >= slog.LevelInfo && next(context.Background(), level)
		},
	)
	otlpHandler := slogmulti.Pipe(minInfo).Handler(
		otelslog.NewHandler("github.com/f-eld-ch/sitrep",
			otelslog.WithLoggerProvider(loggerProvider),
			otelslog.WithSource(true),
		),
	)
	logger := slog.New(
		slogmulti.Fanout(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}),
			otlpHandler,
		),
	)
	slog.SetDefault(logger)

	return loggerProvider, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}

	return ""
}
