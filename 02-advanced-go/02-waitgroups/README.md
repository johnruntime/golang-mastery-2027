# 02. WaitGroups and Mutexes

[Module index](../README.md)

## What You Will Learn

- Wait for a group of goroutines
- Protect shared data with a mutex

## Why This Concept Matters

Unprotected shared data gives wrong results that appear only sometimes.

## Core Explanation

A `sync.WaitGroup` counts running tasks; `Wait` blocks until the count is zero. `wg.Go` (Go 1.25) starts a goroutine and does the counting for you. A `sync.Mutex` lets one goroutine at a time into a section of code. `sync.RWMutex` also allows many simultaneous readers.

## Syntax and Fundamentals

```go
var wg sync.WaitGroup
wg.Go(task)   // Go 1.25+
wg.Wait()

// older style
wg.Add(1)
go func() { defer wg.Done(); task() }()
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

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func main() {
	var wg sync.WaitGroup
	var counter SafeCounter

	for range 1000 {
		wg.Go(counter.Inc)
	}
	wg.Wait()

	fmt.Println("count:", counter.Value())
}
```
<!-- end -->

## Code Walkthrough

- `counter.Inc` is a method value, so it can be passed to `wg.Go`.
- The lock makes `c.n++` safe.
- `Wait` guarantees all 1000 calls finished before reading.

## Expected Output

<!-- output -->
```text
count: 1000
```
<!-- end -->

## Common Mistakes

- Calling `wg.Add` inside the goroutine.
- Copying a struct that holds a mutex.
- Locking twice in the same goroutine, which deadlocks.

## Best Practices

- Keep the mutex next to the data it protects.
- Hold locks briefly.

## Real-World Applications

In-memory caches and metrics counters. The course's [URL shortener](../../09-real-world-projects/02-url-shortener/README.md) uses an `RWMutex`.

## Practice Exercises

1. Remove the mutex and run `go run -race .`.
2. Rewrite the counter with `atomic.Int64`.

**Graded exercise:** complete [the stub](../../exercises/15-waitgroups/waitgroups.go), run `go test -race ./exercises/15-waitgroups`, then compare with [the solution](../../solutions/15-waitgroups/waitgroups.go).

## Challenge Questions

1. When is an atomic better than a mutex?
2. Why can an `RWMutex` be slower than a `Mutex`?

## Further Reading

- [Package sync](https://pkg.go.dev/sync)

## What Comes Next

[Channels](../03-channels/README.md)
