package main

import (
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(handler())
	t.Cleanup(srv.Close)

	got, err := fetch(srv.Client(), srv.URL+"/hello/ada")
	if err != nil || got != "hello ada" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := fetch(srv.Client(), srv.URL+"/missing"); err == nil {
		t.Error("expected an error for 404")
	}
}
