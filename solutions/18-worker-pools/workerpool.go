package workerpool

import "sync"

// Map applies f to every item using at most `workers` goroutines, keeping order.
// workers is at least 1.
func Map(workers int, items []int, f func(int) int) []int {
	out := make([]int, len(items))
	in := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range in {
				out[i] = f(items[i])
			}
		})
	}
	for i := range items {
		in <- i
	}
	close(in)
	wg.Wait()
	return out
}
