package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestShortenAndRedirect(t *testing.T) {
	h := NewHandler(NewStore())
	rec := do(h, http.MethodPost, "/links", `{"url":"https://go.dev/doc"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	var res shortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	got := do(h, http.MethodGet, "/"+res.Code, "")
	if got.Code != http.StatusFound || got.Header().Get("Location") != "https://go.dev/doc" {
		t.Errorf("status = %d, location = %q", got.Code, got.Header().Get("Location"))
	}
}

func TestErrors(t *testing.T) {
	h := NewHandler(NewStore())
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad JSON", "POST", "/links", `{`, 400},
		{"unknown field", "POST", "/links", `{"link":"x"}`, 400},
		{"bad scheme", "POST", "/links", `{"url":"javascript:alert(1)"}`, 400},
		{"too large", "POST", "/links", `{"url":"https://a.io/` + strings.Repeat("a", maxBody) + `"}`, 400},
		{"missing code", "GET", "/nope", "", 404},
		{"wrong method", "DELETE", "/links", "", 405},
		{"health", "GET", "/healthz", "", 204},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := do(h, tt.method, tt.path, tt.body).Code; got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestStoreConcurrent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			code := s.Save("https://go.dev")
			if _, ok := s.Lookup(code); !ok {
				t.Error("saved link not found")
			}
		})
	}
	wg.Wait()
}
