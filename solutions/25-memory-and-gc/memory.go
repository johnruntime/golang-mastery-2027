package memory

// Squares returns the squares of 0..n-1 using a single allocation.
func Squares(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i * i
	}
	return out
}
