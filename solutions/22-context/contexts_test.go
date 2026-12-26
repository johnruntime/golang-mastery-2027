package contexts

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSumUntil(t *testing.T) {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	if n, err := SumUntil(context.Background(), ch); n != 3 || err != nil {
		t.Errorf("got %d, %v", n, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := SumUntil(ctx, make(chan int)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
}
