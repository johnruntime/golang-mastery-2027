package ratelimit

import "testing"

func TestAllow(t *testing.T) {
	l := &Limiter{Max: 2}
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("first two calls should pass")
	}
	if l.Allow("a") {
		t.Error("third call should be refused")
	}
	if !l.Allow("b") {
		t.Error("another key has its own limit")
	}
}
