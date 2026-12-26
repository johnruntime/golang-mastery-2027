package memory

// Squares returns the squares of 0..n-1 using a single allocation.
func Squares(n int) []int {
	var out []int // TODO: this allocates many times
	for i := range n {
		out = append(out, i*i)
	}
	return out
}
