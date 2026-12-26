package workerpool

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestMap(t *testing.T) {
	var running, peak atomic.Int32
	got := Map(2, []int{1, 2, 3, 4}, func(n int) int {
		now := running.Add(1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(5 * time.Millisecond)
		running.Add(-1)
		return n * 10
	})
	if !slices.Equal(got, []int{10, 20, 30, 40}) {
		t.Errorf("got %v", got)
	}
	if peak.Load() > 2 {
		t.Errorf("%d calls ran at once, want at most 2", peak.Load())
	}
}
