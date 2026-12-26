# 01. Goroutines

[Module index](../README.md)

## What You Will Learn

- Start a goroutine
- Wait for it to finish
- Avoid the simplest data race

## Why This Concept Matters

Goroutines let one program handle many things at once, such as thousands of network requests.

## Core Explanation

A goroutine is a function running independently, scheduled by the Go runtime onto operating system threads. It starts with a small stack that grows as needed. **Concurrency** is structuring work as independent tasks; **parallelism** is running them at the same instant. When `main` returns, the program ends, whether or not other goroutines have finished.

## Syntax and Fundamentals

```go
go doWork()
go func() { fmt.Println("hi") }()
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- `go square(...)` returns immediately.
- Each goroutine writes a different slice element, so they do not conflict.
- Receiving five times from `done` waits for all five. The next lesson shows a neater way.

## Expected Output

<!-- output -->
```text
[0 1 4 9 16]
finished quickly: true
```
<!-- end -->

## Common Mistakes

- Using `time.Sleep` to wait.
- Writing the same variable from several goroutines without synchronisation.
- Starting a goroutine that can never exit (a leak).

## Best Practices

- Know how every goroutine ends.
- Run tests with `go test -race`.

## Real-World Applications

`net/http` serves each connection in its own goroutine.

## Practice Exercises

1. Print from three goroutines and observe that the order varies.
2. Remove the receive loop and explain the result.

**Graded exercise:** complete [the stub](../../exercises/14-goroutines/goroutines.go), run `go test -race ./exercises/14-goroutines`, then compare with [the solution](../../solutions/14-goroutines/goroutines.go).

## Challenge Questions

1. Why is `count++` from two goroutines unsafe?
2. What happens to other goroutines when `main` returns?

## Further Reading

- [Effective Go: goroutines](https://go.dev/doc/effective_go#goroutines)
- [Race detector](https://go.dev/doc/articles/race_detector)

## What Comes Next

[WaitGroups and Mutexes](../02-waitgroups/README.md)
