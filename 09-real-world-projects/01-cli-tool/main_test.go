package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok" {
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	urls := []string{srv.URL + "/ok", srv.URL + "/missing", "://bad"}
	got := check(t.Context(), srv.Client(), 2, urls)

	if got[0].Status != 200 || got[1].Status != 404 || got[2].Err == nil {
		t.Errorf("got %+v", got)
	}
	if failed := report(io.Discard, got); failed != 2 {
		t.Errorf("failed = %d, want 2", failed)
	}
}
