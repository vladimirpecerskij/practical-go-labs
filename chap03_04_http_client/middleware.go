package main

import (
	"errors"
	"log"
	"net/http"
	"time"
)

type AddHeadersMiddleware struct {
	headers map[string]string
	next    http.RoundTripper
}

func (h AddHeadersMiddleware) RoundTrip(r *http.Request) (*http.Response, error) {
	reqCopy := r.Clone(r.Context())
	for k, v := range h.headers {
		reqCopy.Header.Add(k, v)
	}
	rt := h.next
	if rt == nil {
		rt = http.DefaultTransport
	}
	return rt.RoundTrip(reqCopy)
}

func createResilientClient(timeout time.Duration, disableRedirect bool, headers map[string]string) *http.Client {
	c := &http.Client{
		Timeout: timeout,
		Transport: AddHeadersMiddleware{
			headers: headers,
			next:    http.DefaultTransport,
		},
	}
	if disableRedirect {
		c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return errors.New("redirects disabled")
		}
	}
	_ = log.LstdFlags
	return c
}
