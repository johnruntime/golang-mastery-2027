package selecting

import (
	"testing"
	"time"
)

func TestReceive(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	if v, ok := Receive(ch, time.Second); v != 7 || !ok {
		t.Errorf("got %d %v", v, ok)
	}
	if _, ok := Receive(ch, 10*time.Millisecond); ok {
		t.Error("expected timeout")
	}
}
