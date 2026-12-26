# 13. Escape Analysis

[Module index](../README.md)

## What You Will Learn

- Stack versus heap
- Read the compiler's escape decisions

## Why This Concept Matters

Knowing why a value reaches the heap helps you fix hot spots.

## Core Explanation

The compiler keeps a value on the **stack** when it can prove nothing uses it after the function returns. Otherwise it **escapes** to the **heap**. Returning a pointer often causes this, though inlining can avoid it. These are compiler optimisations, not language guarantees.

## Syntax and Fundamentals

```bash
go build -gcflags=-m .
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"testing"
)

type point struct{ x, y int }

var sink *point

//go:noinline
func byValue() point { return point{1, 2} }

//go:noinline
func byPointer() *point { return &point{1, 2} }

func main() {
	var total int
	v := testing.AllocsPerRun(100, func() { total += byValue().x })
	p := testing.AllocsPerRun(100, func() { sink = byPointer() })

	fmt.Println("heap allocations by value:", v)
	fmt.Println("heap allocations by pointer:", p)
}
```
<!-- end -->

## Code Walkthrough

- `//go:noinline` stops inlining so the difference is visible. Do not use it in normal code.
- The returned pointer must outlive the call, so it is heap allocated.

## Expected Output

<!-- output -->
```text
heap allocations by value: 0
heap allocations by pointer: 1
```
<!-- end -->

## Common Mistakes

- Assuming `new` or `&` always means the heap.
- Contorting code to avoid allocations that do not matter.

## Best Practices

- Write clear code, benchmark, then look at escapes on hot paths only.

## Real-World Applications

Parsers, serialisers and request paths handling very high volume.

## Practice Exercises

1. Run the command above and find the line that says `escapes to heap`.
2. Remove `//go:noinline` and compare.

**Graded exercise:** complete [the stub](../../exercises/26-escape-analysis/escape.go), run `go test ./exercises/26-escape-analysis`, then compare with [the solution](../../solutions/26-escape-analysis/escape.go).

## Challenge Questions

1. Why might storing a value in an interface allocate?
2. Why is stack allocation cheaper?

## Further Reading

- [Go FAQ: stack or heap](https://go.dev/doc/faq#stack_or_heap)

## What Comes Next

[Benchmarking and Profiling with pprof](../14-benchmarking-and-pprof/README.md)
