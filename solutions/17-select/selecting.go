package selecting

import "time"

// Receive returns the next value from ch, or false after timeout.
func Receive(ch <-chan int, timeout time.Duration) (int, bool) {
	select {
	case v, ok := <-ch:
		return v, ok
	case <-time.After(timeout):
		return 0, false
	}
}
