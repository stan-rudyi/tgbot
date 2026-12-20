package telemetry

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestEndToEndTracePropagation(t *testing.T) {
	ctx := context.Background()

	exporter := tracetest.NewInMemoryExporter()

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSyncer(exporter),
	)
	defer tp.Shutdown(ctx)

	mp := sdkmetric.NewMeterProvider()
	defer mp.Shutdown(ctx)

	var logs bytes.Buffer

	obs, err := newTelemetry(
		tp.Tracer("test"),
		mp.Meter("test"),
		slog.New(slog.NewJSONHandler(&logs, nil)),
	)
	if err != nil {
		t.Fatal(err)
	}

	received := make(chan trace.SpanContext, 1)

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			remoteCtx := propagation.TraceContext{}.Extract(
				r.Context(),
				propagation.HeaderCarrier(r.Header),
			)

			received <- trace.SpanContextFromContext(remoteCtx)

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		}),
	)
	defer server.Close()

	err = obs.Observe(ctx, "start",
		func(ctx context.Context) error {
			return obs.CallTelegram(
				ctx,
				server.Client(),
				server.URL,
				"fake-test-token",
				"sendMessage",
				map[string]any{
					"chat_id": 1,
					"text":    "test",
				},
			)
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	spans := exporter.GetSpans()

	if len(spans) != 3 {
		t.Fatalf("expected 3 spans, got %d", len(spans))
	}

	byName := map[string]tracetest.SpanStub{}

	for _, span := range spans {
		byName[span.Name] = span
	}

	root := byName["telegram.update"]
	handler := byName["command.start"]
	client := byName["telegram.sendMessage"]

	traceID := root.SpanContext.TraceID()

	if !traceID.IsValid() {
		t.Fatal("root TraceID is invalid")
	}

	for _, span := range spans {
		if span.SpanContext.TraceID() != traceID {
			t.Fatalf("different TraceID in span %s", span.Name)
		}
	}

	if handler.Parent.SpanID() != root.SpanContext.SpanID() {
		t.Fatal("handler parent is not the root span")
	}

	if client.Parent.SpanID() != handler.SpanContext.SpanID() {
		t.Fatal("client parent is not the handler span")
	}

	remote := <-received

	if remote.TraceID() != traceID {
		t.Fatal("TraceID was not propagated over HTTP")
	}

	if remote.SpanID() != client.SpanContext.SpanID() {
		t.Fatal("incorrect HTTP traceparent span ID")
	}

	if !strings.Contains(logs.String(), traceID.String()) {
		t.Fatal("TraceID is missing from structured logs")
	}

	if strings.Contains(logs.String(), "fake-test-token") {
		t.Fatal("Telegram token leaked into logs")
	}

	t.Logf("End-to-end TraceID verified: %s", traceID)
}
