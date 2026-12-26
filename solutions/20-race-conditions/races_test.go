package races

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestBuy(t *testing.T) {
	tickets := &Tickets{Left: 100}
	var sold atomic.Int32
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(func() {
			if tickets.Buy() {
				sold.Add(1)
			}
		})
	}
	wg.Wait()
	if sold.Load() != 100 || tickets.Left != 0 {
		t.Errorf("sold %d, left %d", sold.Load(), tickets.Left)
	}
}
