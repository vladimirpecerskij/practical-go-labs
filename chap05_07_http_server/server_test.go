package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareAndHandlers(t *testing.T) {
	var logBuf bytes.Buffer
	logger := log.New(&logBuf, "", 0)
	ts := httptest.NewServer(setupServer(logger))
	defer ts.Close()

	// 1. Проверка перехвата паники (HTTP 500 + запись в лог)
	resp, err := http.Get(ts.URL + "/panic")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on /panic, got %d", resp.StatusCode)
	}
	if !strings.Contains(logBuf.String(), "panic detected") {
		t.Errorf("expected panic log, got %q", logBuf.String())
	}

	// 2. Проверка строгого потокового JSON-декодера
	validStream := `{"user_ip":"10.0.0.1","event":"login"}{"user_ip":"10.0.0.2","event":"logout"}`
	respOk, _ := http.Post(ts.URL+"/decode", "application/json", strings.NewReader(validStream))
	bodyOk, _ := io.ReadAll(respOk.Body)
	respOk.Body.Close()
	if string(bodyOk) != "decoded=2" {
		t.Fatalf("expected decoded=2, got %q", string(bodyOk))
	}

	invalidStream := `{"user_ip":"10.0.0.1","event":"login","unknown_field":123}`
	respBad, _ := http.Post(ts.URL+"/decode", "application/json", strings.NewReader(invalidStream))
	respBad.Body.Close()
	if respBad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown JSON field, got %d", respBad.StatusCode)
	}

	// 3. Проверка http.TimeoutHandler (HTTP 503)
	respSlow, _ := http.Get(ts.URL + "/slow")
	respSlow.Body.Close()
	if respSlow.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on /slow timeout, got %d", respSlow.StatusCode)
	}
}

func TestTLSAndHTTP2Server(t *testing.T) {
	var logBuf bytes.Buffer
	logger := log.New(&logBuf, "", 0)
	ts := httptest.NewUnstartedServer(setupServer(logger))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	defer ts.Close()

	client := ts.Client()
	resp, err := client.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !strings.Contains(logBuf.String(), "protocol=HTTP/2.0") {
		t.Fatalf("expected HTTP/2.0 in logs, got %q", logBuf.String())
	}
}
