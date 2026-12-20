package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type Telemetry struct {
	tracer   trace.Tracer
	logger   *slog.Logger
	updates  metric.Int64Counter
	commands metric.Int64Counter
	failures metric.Int64Counter
	duration metric.Float64Histogram
	active   metric.Int64UpDownCounter
	info     metric.Int64Gauge
}

func New(
	ctx context.Context,
	version string,
	logger *slog.Logger,
) (*Telemetry, func(context.Context) error, error) {
	environment := os.Getenv("DEPLOYMENT_ENVIRONMENT")
	if environment == "" {
		environment = "local"
	}

	res := resource.NewSchemaless(
		attribute.String("service.name", "tgbot"),
		attribute.String("service.version", version),
		attribute.String("deployment.environment.name", environment),
	)

	traceExporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithBatcher(traceExporter),
	)

	metricExporter, err := otlpmetricgrpc.New(ctx)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, nil, err
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(
				metricExporter,
				sdkmetric.WithInterval(10*time.Second),
			),
		),
	)

	shutdown := func(ctx context.Context) error {
		return errors.Join(mp.Shutdown(ctx), tp.Shutdown(ctx))
	}

	t, err := newTelemetry(
		tp.Tracer("tgbot"),
		mp.Meter("tgbot"),
		logger,
	)
	if err != nil {
		_ = shutdown(ctx)
		return nil, nil, err
	}

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)

	t.info.Record(ctx, 1)

	return t, shutdown, nil
}

func newTelemetry(
	tracer trace.Tracer,
	meter metric.Meter,
	logger *slog.Logger,
) (*Telemetry, error) {
	t := &Telemetry{
		tracer: tracer,
		logger: logger,
	}

	var err error

	t.updates, err = meter.Int64Counter("tgbot_updates")
	if err != nil {
		return nil, err
	}

	t.commands, err = meter.Int64Counter("tgbot_commands")
	if err != nil {
		return nil, err
	}

	t.failures, err = meter.Int64Counter("tgbot_errors")
	if err != nil {
		return nil, err
	}

	t.duration, err = meter.Float64Histogram(
		"tgbot_request_duration",
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			0.005, 0.01, 0.025, 0.05,
			0.1, 0.25, 0.5, 1, 2.5, 5, 10,
		),
	)
	if err != nil {
		return nil, err
	}

	t.active, err = meter.Int64UpDownCounter(
		"tgbot_active_requests",
	)
	if err != nil {
		return nil, err
	}

	t.info, err = meter.Int64Gauge("tgbot_info")
	if err != nil {
		return nil, err
	}

	return t, nil
}

func (t *Telemetry) Log(
	ctx context.Context,
	level slog.Level,
	message string,
	args ...any,
) {
	sc := trace.SpanContextFromContext(ctx)

	if sc.IsValid() {
		args = append(args,
			"trace_id", sc.TraceID().String(),
			"span_id", sc.SpanID().String(),
		)
	}

	t.logger.Log(ctx, level, message, args...)
}

func (t *Telemetry) Observe(
	ctx context.Context,
	command string,
	handler func(context.Context) error,
) error {
	ctx, root := t.tracer.Start(
		ctx,
		"telegram.update",
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			attribute.String("bot.command", command),
		),
	)
	defer root.End()

	start := time.Now()

	attrs := metric.WithAttributes(
		attribute.String("command", command),
	)

	t.active.Add(ctx, 1)
	defer t.active.Add(ctx, -1)

	switch command {
	case "start", "help", "button":
		t.commands.Add(ctx, 1, attrs)
	}

	t.Log(ctx, slog.LevelInfo,
		"Telegram update received",
		"command", command,
	)

	handlerCtx, span := t.tracer.Start(
		ctx,
		"command."+command,
	)

	t.Log(handlerCtx, slog.LevelInfo,
		"Command handler started",
		"command", command,
	)

	err := handler(handlerCtx)

	status := "success"

	if err != nil {
		status = "error"
		span.RecordError(err)
		span.SetStatus(codes.Error, "handler failed")
		root.SetStatus(codes.Error, "update failed")
		t.failures.Add(ctx, 1, attrs)

		t.Log(handlerCtx, slog.LevelError,
			"Command handler failed",
			"command", command,
		)
	} else {
		span.SetStatus(codes.Ok, "")
		root.SetStatus(codes.Ok, "")

		t.Log(handlerCtx, slog.LevelInfo,
			"Command handler completed",
			"command", command,
		)
	}

	span.End()

	elapsed := time.Since(start).Seconds()

	resultAttrs := metric.WithAttributes(
		attribute.String("command", command),
		attribute.String("status", status),
	)

	t.updates.Add(ctx, 1, resultAttrs)
	t.duration.Record(ctx, elapsed, resultAttrs)

	t.Log(ctx, slog.LevelInfo,
		"Telegram update completed",
		"command", command,
		"status", status,
		"duration_seconds", elapsed,
	)

	return err
}
