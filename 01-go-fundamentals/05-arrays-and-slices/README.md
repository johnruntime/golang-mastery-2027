# 05. Arrays and Slices

[Module index](../README.md)

## What You Will Learn

- Tell arrays and slices apart
- Predict what `append` does
- Avoid accidental data sharing

## Why This Concept Matters

Slices are everywhere in Go, and shared backing arrays cause subtle bugs.

## Core Explanation

An **array** has a fixed length that is part of its type, and assigning it copies every element. A **slice** is a small header (pointer, length, capacity) over an array. Slicing does not copy. `append` writes into spare capacity if there is any, otherwise it allocates a new array.

```mermaid
flowchart LR
  V["view: ptr, len 2, cap 3"] --> E1
  subgraph base array
    E0[10] --- E1[20] --- E2[30] --- E3[40]
  end
```

## Syntax and Fundamentals

```go
s := make([]int, 0, 10) // len 0, cap 10
s = append(s, 1, 2)
part := s[1:2]          // shares memory
limited := s[0:1:1]     // third index caps capacity
n := copy(dst, src)
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	arr := [3]int{1, 2, 3}
	copyOfArr := arr
	copyOfArr[0] = 99
	fmt.Println("arrays copy:", arr, copyOfArr)

	base := []int{10, 20, 30, 40}
	view := base[1:3]
	fmt.Println("view:", view, "len:", len(view), "cap:", cap(view))

	view = append(view, 999) // still inside capacity
	fmt.Println("base changed:", base)

	safe := base[1:3:3] // capacity limited to 2
	safe = append(safe, 7)
	safe[0] = -1
	fmt.Println("base unchanged:", base, "safe:", safe)

	clone := slices.Clone(base)
	slices.Sort(clone)
	fmt.Println("sorted clone:", clone, "contains 40:", slices.Contains(clone, 40))
}
```
<!-- end -->

## Code Walkthrough

- Changing `copyOfArr` leaves `arr` alone.
- Appending to `view` overwrote `base[3]` because there was spare capacity.
- The full slice expression forces `append` to allocate.
- `slices.Clone` gives an independent copy.

## Expected Output

<!-- output -->
```text
arrays copy: [1 2 3] [99 2 3]
view: [20 30] len: 2 cap: 3
base changed: [10 20 30 999]
base unchanged: [10 20 30 999] safe: [-1 30 7]
sorted clone: [10 20 30 999] contains 40: false
```
<!-- end -->

## Common Mistakes

- Forgetting to assign the result of `append`.
- `make([]int, n)` followed by `append`, which leaves `n` zeros at the front.
- Keeping a tiny slice of a huge one, which keeps the huge array in memory.

## Best Practices

- Preallocate capacity when the size is known.
- Copy before storing a slice a caller gave you.

## Real-World Applications

Batching database inserts and paginating results are slicing problems.

## Practice Exercises

1. Remove duplicates from a sorted slice.
2. Split a slice into chunks of size `n`.

**Graded exercise:** complete [the stub](../../exercises/05-arrays-and-slices/arraysandslices.go), then run `go test ./exercises/05-arrays-and-slices`. Compare with [the solution](../../solutions/05-arrays-and-slices/arraysandslices.go) afterwards.

## Challenge Questions

1. Why must `append` return a value?
2. How is a nil slice different from an empty one in JSON?

## Further Reading

- [Slices: usage and internals](https://go.dev/blog/slices-intro)
- [Package slices](https://pkg.go.dev/slices)

## What Comes Next

[Maps](../06-maps/README.md)
