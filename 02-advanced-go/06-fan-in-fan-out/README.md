# 06. Fan-out and Fan-in

[Module index](../README.md)

## What You Will Learn

- Split work across goroutines (fan-out)
- Combine their results into one channel (fan-in)

## Why This Concept Matters

Querying several services at once takes about as long as the slowest one, not the sum of all of them.

## Core Explanation

**Fan-out** means several goroutines doing work in parallel. **Fan-in** merges their output. A shared output channel must be closed exactly once, after all senders are done.

## Syntax and Fundamentals

```go
go func() {
	wg.Wait()
	close(out)
}()
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- Each input gets its own forwarding goroutine.
- A separate goroutine waits and closes, so `merge` can return immediately.

## Expected Output

<!-- output -->
```text
[1 2 3 4 5]
```
<!-- end -->

## Common Mistakes

- Calling `wg.Wait` before returning the channel, which deadlocks.
- Closing the output from each sender.
- Assuming results arrive in order.

## Best Practices

- Give consumers a way to cancel if they might stop early.

## Real-World Applications

Search aggregation and collecting logs from many sources.

## Practice Exercises

1. Add a `context.Context` to `merge`.
2. Tag each value with its source.

**Graded exercise:** complete [the stub](../../exercises/19-fan-in-fan-out/fanin.go), run `go test -race ./exercises/19-fan-in-fan-out`, then compare with [the solution](../../solutions/19-fan-in-fan-out/fanin.go).

## Challenge Questions

1. What leaks if the consumer reads only one value?
2. Why is closing twice a panic?

## Further Reading

- [Pipelines and cancellation](https://go.dev/blog/pipelines)

## What Comes Next

[Race Conditions and Atomics](../07-race-conditions/README.md)
