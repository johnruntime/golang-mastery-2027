package waitgroups

import "sync"

// Sum adds the numbers using one goroutine per number.
func Sum(nums []int) int {
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		total int
	)
	for _, n := range nums {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			total += n
		})
	}
	wg.Wait()
	return total
}
