package main

import (
	"fmt"
	"sync"
)

type result struct{ job, square int }

func pool(workers int, jobs []int) []result {
	in := make(chan int) // indexes of jobs
	out := make([]result, len(jobs))
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for i := range in {
				out[i] = result{jobs[i], jobs[i] * jobs[i]}
			}
		})
	}
	for i := range jobs {
		in <- i
	}
	close(in) // lets the workers finish
	wg.Wait()
	return out
}

func main() {
	for _, r := range pool(3, []int{1, 2, 3, 4, 5}) {
		fmt.Printf("%d squared is %d\n", r.job, r.square)
	}
}
