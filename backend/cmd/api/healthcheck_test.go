package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunHealthcheck(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer ok.Close()
	if got := runHealthcheck(ok.URL); got != 0 {
		t.Fatalf("healthy endpoint exit = %d, want 0", got)
	}

	unavailable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	defer unavailable.Close()
	if got := runHealthcheck(unavailable.URL); got != 1 {
		t.Fatalf("unhealthy endpoint exit = %d, want 1", got)
	}
	if got := runHealthcheck("http://127.0.0.1:1/health/live"); got != 1 {
		t.Fatalf("unreachable endpoint exit = %d, want 1", got)
	}
}
