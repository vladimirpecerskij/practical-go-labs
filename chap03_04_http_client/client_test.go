package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchPackageDataAndHeaders(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Client-Id") != "netops-cli" {
			t.Errorf("missing custom header X-Client-Id")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"name":"pkg1","version":"1.0"},{"name":"pkg2","version":"2.1"}]`)
	}))
	defer ts.Close()

	client := createResilientClient(2*time.Second, true, map[string]string{"X-Client-Id": "netops-cli"})
	pkgs, err := fetchPackageData(client, ts.URL)
	if err != nil || len(pkgs) != 2 || pkgs[0].Name != "pkg1" {
		t.Fatalf("unexpected packages result: %+v (err=%v)", pkgs, err)
	}
}

func TestClientTimeoutWithChannel(t *testing.T) {
	shutdown := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-shutdown
	}))
	defer ts.Close()
	defer close(shutdown)

	client := createResilientClient(50*time.Millisecond, false, nil)
	_, err := fetchPackageData(client, ts.URL)
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected deadline exceeded error, got: %v", err)
	}
}

func TestMultiPartCreation(t *testing.T) {
	body, ctype, err := createMultiPartMessage("demo", "0.1", "app.tar.gz", strings.NewReader("binary-bytes"))
	if err != nil || !strings.HasPrefix(ctype, "multipart/form-data; boundary=") || len(body) == 0 {
		t.Fatalf("multipart creation failed: ctype=%q, err=%v", ctype, err)
	}
}
