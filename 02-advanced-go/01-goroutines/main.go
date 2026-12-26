package main

import (
	"fmt"
	"time"
)

func square(n int, results []int, done chan<- struct{}) {
	results[n] = n * n // each goroutine owns one element
	done <- struct{}{}
}

func main() {
	const count = 5
	results := make([]int, count)
	done := make(chan struct{})

	start := time.Now()
	for i := range count {
		go square(i, results, done)
	}
	for range count {
		<-done // wait for every goroutine
	}

	fmt.Println(results)
	fmt.Println("finished quickly:", time.Since(start) < time.Second)
}
