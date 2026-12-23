package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTelemetryAndConfig(t *testing.T) {
	t.Setenv("X_AUTH_TOKEN", "secret-token-999")
	rawCfg := "listen_addr: :9090\nauth_token: ${X_AUTH_TOKEN}\nlog_level: 2\n"

	cfg, err := LoadConfigFromTemplate(rawCfg)
	if err != nil || cfg.AuthToken != "secret-token-999" || cfg.ListenAddr != ":9090" {
		t.Fatalf("unexpected config: %+v (err=%v)", cfg, err)
	}

	var logBuf bytes.Buffer
	tel := NewTelemetry(&logBuf, "pkg-server", "1.0.0")
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})

	ts := httptest.NewServer(tel.InstrumentMiddleware(mux))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	var logEntry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &logEntry); err != nil {
		t.Fatalf("expected valid JSON log, got %q: %v", logBuf.String(), err)
	}
	if logEntry["service"] != "pkg-server" || tel.RequestCount.Load() != 1 {
		t.Fatalf("unexpected telemetry state: %+v", logEntry)
	}
}
