package mocking

import (
	"testing"
	"time"
)

func TestGreeting(t *testing.T) {
	at := func(hour int) func() time.Time {
		return func() time.Time { return time.Date(2027, 1, 1, hour, 0, 0, 0, time.UTC) }
	}
	if got := Greeting(at(11)); got != "Good morning" {
		t.Errorf("got %q", got)
	}
	if got := Greeting(at(12)); got != "Good afternoon" {
		t.Errorf("got %q", got)
	}
}
