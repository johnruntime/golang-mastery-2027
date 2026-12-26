package main

import "fmt"

func generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * 2
		}
	}()
	return out
}

func main() {
	for v := range double(generate(4)) {
		fmt.Println(v)
	}

	buffered := make(chan string, 2)
	buffered <- "a" // does not block
	buffered <- "b"
	close(buffered)
	fmt.Println(<-buffered, <-buffered)

	v, ok := <-buffered
	fmt.Printf("%q %v\n", v, ok)
}
