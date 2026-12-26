# 05. Worker Pools

[Module index](../README.md)

## What You Will Learn

- Limit how much work runs at once
- Distribute jobs over a channel
- Keep results in order

## Why This Concept Matters

Starting a goroutine per job can exhaust memory, sockets or a database's connections. A pool sets a ceiling.

## Core Explanation

A fixed number of **workers** receive jobs from one channel. Closing the channel ends their `range` loops. Writing each result to its own index keeps the original order without a lock.

## Syntax and Fundamentals

```go
for range workers {
	wg.Go(func() {
		for job := range jobs { handle(job) }
	})
}
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- Three workers share five jobs.
- `close(in)` comes after the last send.
- `Wait` returns before the results are read.

## Expected Output

<!-- output -->
```text
1 squared is 1
2 squared is 4
3 squared is 9
4 squared is 16
5 squared is 25
```
<!-- end -->

## Common Mistakes

- Forgetting `close`, so workers never exit.
- Sending all jobs before starting workers on an unbuffered channel.
- Using zero workers, which blocks forever.

## Best Practices

- Size CPU-bound pools near `runtime.GOMAXPROCS(0)`; size I/O pools by what the other side can take.

## Real-World Applications

Image resizing, bulk email and import jobs.

## Practice Exercises

1. Return an error per job.
2. Stop early when a context is cancelled.

**Graded exercise:** complete [the stub](../../exercises/18-worker-pools/workerpool.go), run `go test -race ./exercises/18-worker-pools`, then compare with [the solution](../../solutions/18-worker-pools/workerpool.go).

## Challenge Questions

1. When would a buffered job channel help?
2. How does a semaphore channel differ from a pool?

## Further Reading

- [Effective Go: channels](https://go.dev/doc/effective_go#channels)

## What Comes Next

[Fan-out and Fan-in](../06-fan-in-fan-out/README.md)
