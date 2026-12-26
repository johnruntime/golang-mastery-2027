# 10. Generics

[Module index](../README.md)

## What You Will Learn

- Write generic functions and types
- Choose constraints

## Why This Concept Matters

Generics remove duplicated code while keeping compile-time type checks.

## Core Explanation

A **type parameter** is a placeholder filled in by each use. A **constraint** is an interface saying which types are allowed. `~int` means any type whose underlying type is `int`. `comparable` permits `==`; `cmp.Ordered` permits `<`.

## Syntax and Fundamentals

```go
func F[T any](v T) T
type List[T any] struct{ items []T }
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"cmp"
	"fmt"
	"strconv"
)

type Number interface {
	~int | ~float64
}

func Sum[T Number](values []T) (total T) {
	for _, v := range values {
		total += v
	}
	return total
}

func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

type Cents int

func main() {
	fmt.Println(Sum([]float64{1.5, 2}))
	fmt.Println(Sum([]Cents{100, 250}))
	fmt.Printf("%q\n", Map([]int{1, 2}, strconv.Itoa))
	fmt.Println(Max("go", "c"))

	s := Set[string]{}
	s.Add("a")
	fmt.Println(s.Has("a"), s.Has("b"))
}
```
<!-- end -->

## Code Walkthrough

- `Sum` accepts `Cents` because of `~int`.
- The compiler infers `T` and `U` in `Map`.
- `Set` is a generic map type with methods.

## Expected Output

<!-- output -->
```text
3.5
350
["1" "2"]
go
true false
```
<!-- end -->

## Common Mistakes

- Using generics where an interface with methods is clearer.
- Reimplementing what `slices` and `maps` already provide.

## Best Practices

- Write the concrete version first; generalise on the second real use.

## Real-World Applications

Typed caches, result wrappers and collection helpers.

## Practice Exercises

1. Write `Reduce`.
2. Build a generic stack.

**Graded exercise:** complete [the stub](../../exercises/23-generics/generics.go), run `go test ./exercises/23-generics`, then compare with [the solution](../../solutions/23-generics/generics.go).

## Challenge Questions

1. Why can methods not add new type parameters in this program's Go version?
2. What does `any` forbid you from doing with a value?

## Further Reading

- [Tutorial: generics](https://go.dev/doc/tutorial/generics)
- [When to use generics](https://go.dev/blog/when-generics)

## What Comes Next

[Reflection](../11-reflection/README.md)
