package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, delay time.Duration) <-chan string {
	out := make(chan string, 1) // buffered so the worker never gets stuck
	go func() {
		select {
		case <-time.After(delay):
			out <- "done"
		case <-ctx.Done():
		}
	}()
	return out
}

func wait(delay time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	select {
	case msg := <-worker(ctx, delay):
		return msg
	case <-ctx.Done():
		return ctx.Err().Error()
	}
}

func main() {
	fmt.Println(wait(10 * time.Millisecond))
	fmt.Println(wait(2 * time.Second))

	empty := make(chan int)
	select {
	case v := <-empty:
		fmt.Println(v)
	default:
		fmt.Println("nothing ready")
	}
}
