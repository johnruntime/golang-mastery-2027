package contexts

import "context"

// SumUntil adds values from ch until it closes. If ctx is cancelled first,
// it returns the partial sum and the context's error.
func SumUntil(ctx context.Context, ch <-chan int) (int, error) {
	return 0, nil // TODO
}
