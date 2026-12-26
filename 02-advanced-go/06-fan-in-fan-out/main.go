package main

import (
	"fmt"
	"slices"
	"sync"
)

func source(values ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range values {
			out <- v
		}
	}()
	return out
}

func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Go(func() {
			for v := range ch {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out) // only after every sender has finished
	}()
	return out
}

func main() {
	var got []int
	for v := range merge(source(1, 4), source(2, 5), source(3)) {
		got = append(got, v)
	}
	slices.Sort(got) // arrival order varies
	fmt.Println(got)
}
