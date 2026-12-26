package workerpool

// Map applies f to every item using at most `workers` goroutines, keeping order.
// workers is at least 1.
func Map(workers int, items []int, f func(int) int) []int {
	return nil // TODO
}
