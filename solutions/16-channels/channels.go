package channels

// Squares returns a channel that yields the square of each number, then closes.
func Squares(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n * n
		}
	}()
	return out
}
