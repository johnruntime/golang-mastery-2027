# 14. Benchmarking and Profiling with pprof

[Module index](../README.md)

## What You Will Learn

- Write benchmarks
- Collect CPU and memory profiles
- Read them with pprof

## Why This Concept Matters

Guessing where a program is slow is unreliable. Measure.

## Core Explanation

A **benchmark** is a `Benchmark...` function in a test file; `b.Loop` runs the body enough times to time it. A **profile** samples where CPU time or allocations go. The program here has benchmarks in [`main_test.go`](main_test.go). Timings differ between machines, so none are shown.

## Syntax and Fundamentals

```bash
go test -run='^$' -bench=. -benchmem
go test -run='^$' -bench=Plus -cpuprofile=cpu.out -memprofile=mem.out
go tool pprof -top cpu.out
go tool pprof -http=:0 mem.out
```

For a running server, `net/http/pprof` exposes profiles over HTTP. Serve it only on a private address.

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"strings"
)

func joinPlus(words []string) string {
	s := ""
	for _, w := range words {
		s += w
	}
	return s
}

func joinBuilder(words []string) string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
	}
	return b.String()
}

func main() {
	words := []string{"pro", "file", " ", "first"}
	fmt.Println(joinPlus(words))
	fmt.Println(joinPlus(words) == joinBuilder(words))
}
```
<!-- end -->

## Code Walkthrough

- Both functions give the same result.
- `+=` creates a new string each time; `strings.Builder` grows one buffer.
- Run the first command and compare `allocs/op`.

## Expected Output

<!-- output -->
```text
profile first
true
```
<!-- end -->

## Common Mistakes

- Benchmarking with `-race` on.
- Comparing single runs.
- Exposing `/debug/pprof` to the internet.

## Best Practices

- Repeat runs with `-count=10` and compare with `benchstat`.
- Profile a realistic workload.

## Real-World Applications

Investigating high CPU use or memory growth in a service.

## Practice Exercises

1. Benchmark both functions with 10, 100 and 1000 words.
2. Find the top function in a CPU profile.

**Graded exercise:** complete [the stub](../../exercises/27-benchmarking-and-pprof/bench.go), run `go test ./exercises/27-benchmarking-and-pprof`, then compare with [the solution](../../solutions/27-benchmarking-and-pprof/bench.go).

## Challenge Questions

1. What is the difference between flat and cumulative time?
2. Why can a microbenchmark mislead?

## Further Reading

- [Diagnostics](https://go.dev/doc/diagnostics)
- [Profiling Go programs](https://go.dev/blog/pprof)

## What Comes Next

You have finished Module 2. Try the challenges in the [URL shortener](../../09-real-world-projects/02-url-shortener/README.md).
