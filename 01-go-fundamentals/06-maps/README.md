# 06. Maps

[Module index](../README.md)

## What You Will Learn

- Create, read, update and delete entries
- Detect missing keys
- Build a set

## Why This Concept Matters

Maps give fast lookup by key: caches, indexes and counters.

## Core Explanation

A map is a hash table. Reading a missing key returns the zero value. Iteration order is deliberately unspecified. Maps are not safe for concurrent writes.

## Syntax and Fundamentals

```go
m := make(map[string]int)
m["a"]++
v, ok := m["a"]
delete(m, "a")
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	stock := map[string]int{"apple": 5, "banana": 0}
	stock["cherry"] += 3

	if qty, ok := stock["banana"]; ok {
		fmt.Println("banana is listed with", qty)
	}
	if _, ok := stock["mango"]; !ok {
		fmt.Println("mango is not listed")
	}

	delete(stock, "banana")
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(name, stock[name])
	}

	seen := map[string]struct{}{}
	for _, w := range strings.Fields("go is fun go") {
		seen[w] = struct{}{}
	}
	fmt.Println("unique words:", len(seen))
}
```
<!-- end -->

## Code Walkthrough

- `+= 3` works on a missing key because it starts at zero.
- `ok` separates a stored zero from a missing key.
- Sorting the keys gives stable output.
- `struct{}` values take no space, which suits sets.

## Expected Output

<!-- output -->
```text
banana is listed with 0
mango is not listed
apple 5
cherry 3
unique words: 3
```
<!-- end -->

## Common Mistakes

- Writing to a nil map, which panics.
- Relying on iteration order.
- Sharing a map between goroutines without a lock.

## Best Practices

- Pass a size hint to `make` for large maps.
- Sort keys whenever output must be repeatable.

## Real-World Applications

In-memory session stores and request deduplication.

## Practice Exercises

1. Group a list of names by first letter.
2. Invert a `map[string]int`.

**Graded exercise:** complete [the stub](../../exercises/06-maps/maps.go), then run `go test ./exercises/06-maps`. Compare with [the solution](../../solutions/06-maps/maps.go) afterwards.

## Challenge Questions

1. Why can a slice not be a map key?
2. Why can you not take the address of a map element?

## Further Reading

- [Go maps in action](https://go.dev/blog/maps)

## What Comes Next

[Pointers](../07-pointers/README.md)
