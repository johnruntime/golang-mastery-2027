package contexts

import "context"

// SumUntil adds values from ch until it closes. If ctx is cancelled first,
// it returns the partial sum and the context's error.
func SumUntil(ctx context.Context, ch <-chan int) (int, error) {
	total := 0
	for {
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		case v, ok := <-ch:
			if !ok {
				return total, nil
			}
			total += v
		}
	}
}
