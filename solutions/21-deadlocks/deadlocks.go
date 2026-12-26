package deadlocks

// Collect returns the values produced by n goroutines, each sending its index.
// The order does not matter.
func Collect(n int) []int {
	ch := make(chan int)
	var out []int
	for i := range n {
		go func() { ch <- i }()
	}
	for range n {
		out = append(out, <-ch)
	}
	return out
}
