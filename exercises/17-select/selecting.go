package selecting

import "time"

// Receive returns the next value from ch, or false after timeout.
func Receive(ch <-chan int, timeout time.Duration) (int, bool) {
	return 0, false // TODO
}
