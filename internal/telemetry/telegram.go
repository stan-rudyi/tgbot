package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func (t *Telemetry) CallTelegram(
	ctx context.Context,
	client *http.Client,
	baseURL string,
	token string,
	method string,
	payload any,
) (err error) {
	ctx, span := t.tracer.Start(
		ctx,
		"telegram."+method,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("http.request.method", "POST"),
			attribute.String("rpc.method", method),
		),
	)

	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "Telegram API failed")

			t.Log(ctx, slog.LevelError,
				"Telegram API request failed",
				"api_method", method,
			)
		} else {
			span.SetStatus(codes.Ok, "")

			t.Log(ctx, slog.LevelInfo,
				"Telegram API request completed",
				"api_method", method,
			)
		}

		span.End()
	}()

	body, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		return errors.New("cannot encode Telegram request")
	}

	endpoint := baseURL + "/bot" + token + "/" + method

	req, requestErr := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
	)
	if requestErr != nil {
		return errors.New("cannot create Telegram request")
	}

	span.SetAttributes(
		attribute.String("server.address", req.URL.Hostname()),
	)

	req.Header.Set("Content-Type", "application/json")

	propagation.TraceContext{}.Inject(
		ctx,
		propagation.HeaderCarrier(req.Header),
	)

	t.Log(ctx, slog.LevelInfo,
		"Telegram API request started",
		"api_method", method,
	)

	resp, requestErr := client.Do(req)
	if requestErr != nil {
		return errors.New("Telegram HTTP request failed")
	}
	defer resp.Body.Close()

	span.SetAttributes(
		attribute.Int("http.response.status_code", resp.StatusCode),
	)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram HTTP status %d", resp.StatusCode)
	}

	var result struct {
		OK        bool `json:"ok"`
		ErrorCode int  `json:"error_code"`
	}

	if decodeErr := json.NewDecoder(
		io.LimitReader(resp.Body, 1024*1024),
	).Decode(&result); decodeErr != nil {
		return errors.New("cannot decode Telegram response")
	}

	if !result.OK {
		return fmt.Errorf("Telegram API error %d", result.ErrorCode)
	}

	return nil
}
