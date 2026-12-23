package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

type traceKey struct{}

type Telemetry struct {
	Logger       *slog.Logger
	RequestCount atomic.Int64
}

func NewTelemetry(w io.Writer, serviceName, version string) *Telemetry {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})
	base := slog.New(handler).With("service", serviceName, "version", version)
	return &Telemetry{Logger: base}
}

func (t *Telemetry) InstrumentMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		traceID := r.Header.Get("X-Trace-Id")
		if traceID == "" {
			traceID = "trace-auto-001"
		}
		ctx := context.WithValue(r.Context(), traceKey{}, traceID)
		w.Header().Set("X-Trace-Id", traceID)

		next.ServeHTTP(w, r.WithContext(ctx))

		total := t.RequestCount.Add(1)
		t.Logger.Info("http_request_completed",
			"trace_id", traceID,
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", float64(time.Since(start).Microseconds())/1000.0,
			"total_requests", total,
		)
	})
}
