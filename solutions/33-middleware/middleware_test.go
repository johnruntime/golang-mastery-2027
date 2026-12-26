package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireHeader(t *testing.T) {
	calls := 0
	h := RequireHeader("X-Demo", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 401 || calls != 0 {
		t.Errorf("without header: status %d, calls %d", rec.Code, calls)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Demo", "yes")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if calls != 1 {
		t.Errorf("with header: calls %d", calls)
	}
}
