package deadlocks

import (
	"slices"
	"testing"
	"time"
)

func TestCollect(t *testing.T) {
	done := make(chan []int, 1)
	go func() { done <- Collect(3) }()
	select {
	case got := <-done:
		slices.Sort(got)
		if !slices.Equal(got, []int{0, 1, 2}) {
			t.Errorf("got %v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("deadlock: Collect did not return")
	}
}
