# 12. Memory Allocation and Garbage Collection

[Module index](../README.md)

## What You Will Learn

- Where allocations come from
- What the garbage collector does
- How to tune it, after measuring

## Why This Concept Matters

Every heap allocation is work now and work for the collector later.

## Core Explanation

Go manages memory for you. The **garbage collector** finds heap objects still reachable from stacks and globals, and reclaims the rest, mostly while your program keeps running. `GOGC` (default 100) controls how much the heap may grow before the next cycle: higher uses more memory and less CPU. `GOMEMLIMIT` sets a soft memory limit. A "leak" in Go is memory that is still reachable but no longer needed.

## Syntax and Fundamentals

```bash
GODEBUG=gctrace=1 go run .
GOGC=200 GOMEMLIMIT=512MiB ./server
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"runtime"
	"testing"
)

var sink []int // keeps results alive so the compiler cannot discard them

func grow(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	return s
}

func prealloc(n int) []int {
	s := make([]int, 0, n)
	for i := range n {
		s = append(s, i)
	}
	return s
}

func main() {
	a := testing.AllocsPerRun(100, func() { sink = grow(10_000) })
	b := testing.AllocsPerRun(100, func() { sink = prealloc(10_000) })
	fmt.Println("preallocated allocations:", b)
	fmt.Println("growing allocates more:", a > b)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.GC()
	runtime.ReadMemStats(&after)
	fmt.Println("GC cycles advanced:", after.NumGC > before.NumGC)
}
```
<!-- end -->

## Code Walkthrough

- `append` without capacity reallocates and copies as the slice grows.
- `make` with a capacity allocates once.
- `runtime.GC` forces a cycle here for demonstration only.

## Expected Output

<!-- output -->
```text
preallocated allocations: 1
growing allocates more: true
GC cycles advanced: true
```
<!-- end -->

## Common Mistakes

- Calling `runtime.GC` in production code.
- Unbounded maps used as caches.
- Tuning `GOGC` before profiling.

## Best Practices

- Preallocate when you know the size.
- Set `GOMEMLIMIT` below a container's memory limit, leaving headroom.

## Real-World Applications

Services with strict latency targets and containers that get killed for exceeding memory.

## Practice Exercises

1. Compare `strings.Builder` with `+=` in a loop.
2. Read the `gctrace` output.

**Graded exercise:** complete [the stub](../../exercises/25-memory-and-gc/memory.go), run `go test ./exercises/25-memory-and-gc`, then compare with [the solution](../../solutions/25-memory-and-gc/memory.go).

## Challenge Questions

1. Why can a goroutine leak cause a memory leak?
2. What does `sync.Pool` trade off?

## Further Reading

- [A guide to the Go garbage collector](https://go.dev/doc/gc-guide)

## What Comes Next

[Escape Analysis](../13-escape-analysis/README.md)
