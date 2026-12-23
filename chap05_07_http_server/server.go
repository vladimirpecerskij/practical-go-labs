package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type logLine struct {
	UserIP string `json:"user_ip"`
	Event  string `json:"event"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func panicHandler(w http.ResponseWriter, r *http.Request) {
	panic("simulated handler panic")
}

// Упражнение 5.2: Строгое потоковое декодирование JSON с запретом неизвестных полей
func streamDecodeHandler(w http.ResponseWriter, r *http.Request) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	count := 0
	for {
		var line logLine
		err := dec.Decode(&line)
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		count++
	}
	fmt.Fprintf(w, "decoded=%d", count)
}

func loggingMiddleware(h http.Handler, l *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		l.Printf("protocol=%s path=%s method=%s duration=%f", r.Proto, r.URL.Path, r.Method, time.Since(start).Seconds())
	})
}

func panicMiddleware(h http.Handler, l *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rVal := recover(); rVal != nil {
				l.Printf("panic detected: %v", rVal)
				http.Error(w, "Unexpected server error occurred", http.StatusInternalServerError)
			}
		}()
		h.ServeHTTP(w, r)
	})
}

func setupServer(l *log.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/panic", panicHandler)
	mux.HandleFunc("/decode", streamDecodeHandler)

	slowHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(300 * time.Millisecond):
			fmt.Fprint(w, "done")
		case <-r.Context().Done():
			return
		}
	})
	mux.Handle("/slow", http.TimeoutHandler(slowHandler, 50*time.Millisecond, "I ran out of time"))

	return loggingMiddleware(panicMiddleware(mux, l), l)
}
