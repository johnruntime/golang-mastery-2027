package deadlocks

// Collect returns the values produced by n goroutines, each sending its index.
// The order does not matter. This version deadlocks: fix it.
func Collect(n int) []int {
	ch := make(chan int)
	var out []int
	for i := range n {
		ch <- i // TODO: nobody is receiving yet
	}
	for range n {
		out = append(out, <-ch)
	}
	return out
}
