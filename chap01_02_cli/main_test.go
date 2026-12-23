package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestHandleCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantErr error
	}{
		{"no args", []string{}, "", errInvalidSubCommand},
		{"http missing server", []string{"http"}, "", errNoServerSpecified},
		{"http invalid verb", []string{"http", "-verb", "DELETE", "http://localhost"}, "", errInvalidHTTPMethod},
		{"http valid GET", []string{"http", "http://localhost"}, "Executing GET request to http://localhost\n", nil},
		{"grpc valid", []string{"grpc", "-method", "Users.GetUser", "localhost:50051"}, "Executing gRPC call Users.GetUser on localhost:50051 with body {}\n", nil},
	}

	var buf bytes.Buffer
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			err := handleCommand(&buf, tc.args)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if buf.String() != tc.wantOut {
				t.Errorf("expected output %q, got %q", tc.wantOut, buf.String())
			}
		})
	}
}

func TestGetNameWithTimeout(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	name, err := getNameWithTimeout(ctx, strings.NewReader("Alice\n"), &out)
	if err != nil || name != "Alice" {
		t.Fatalf("expected Alice, got %q (err=%v)", name, err)
	}

	pr, pw := io.Pipe()
	defer pw.Close()
	defer pr.Close()
	ctxShort, cancelShort := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelShort()
	gotDefault, err := getNameWithTimeout(ctxShort, pr, &out)
	if !errors.Is(err, context.DeadlineExceeded) || gotDefault != "Default User" {
		t.Fatalf("expected DeadlineExceeded, got %q (err=%v)", gotDefault, err)
	}
}
