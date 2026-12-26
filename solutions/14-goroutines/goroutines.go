package goroutines

// Lengths returns the length of each word, computing each in its own goroutine.
func Lengths(words []string) []int {
	out := make([]int, len(words))
	done := make(chan struct{})
	for i, w := range words {
		go func() {
			out[i] = len(w)
			done <- struct{}{}
		}()
	}
	for range words {
		<-done
	}
	return out
}
