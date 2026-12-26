# 10. Interfaces

[Module index](../README.md)

## What You Will Learn

- Define small interfaces
- Satisfy them implicitly
- Use type assertions and switches

## Why This Concept Matters

Interfaces decouple code and make testing easy.

## Core Explanation

An interface lists methods. Any type with those methods satisfies it, with no `implements` keyword. `any` is the empty interface. An interface value holds a concrete type and a value, so it is nil only when both are unset.

## Syntax and Fundamentals

```go
type Reader interface{ Read(p []byte) (int, error) }
s, ok := v.(fmt.Stringer)
type ReadWriter interface { io.Reader; io.Writer } // embedding
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }
type Square struct{ Side float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }
func (s Square) Area() float64 { return s.Side * s.Side }

func total(shapes []Shape) (sum float64) {
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func describe(v any) string {
	switch x := v.(type) {
	case Circle:
		return fmt.Sprintf("circle r=%.0f", x.R)
	case Shape:
		return "some shape"
	default:
		return fmt.Sprintf("not a shape: %T", x)
	}
}

func main() {
	shapes := []Shape{Circle{R: 1}, Square{Side: 2}}
	fmt.Printf("total area: %.2f\n", total(shapes))
	for _, s := range shapes {
		fmt.Println(describe(s))
	}
	fmt.Println(describe(42))
}
```
<!-- end -->

## Code Walkthrough

- `total` works with any present or future shape.
- The type switch checks cases in order, so `Circle` comes before `Shape`.

## Expected Output

<!-- output -->
```text
total area: 7.14
circle r=1
some shape
not a shape: int
```
<!-- end -->

## Common Mistakes

- Returning a nil `*MyError` as `error`; the interface is then not nil.
- Declaring large interfaces before there is a second use.

## Best Practices

- Define interfaces where they are used.
- Accept interfaces, return concrete types, as a default rather than a law.

## Real-World Applications

`io.Writer` lets the same code write to files, sockets and HTTP responses. The exercise's fake replaces a real email sender in tests.

## Practice Exercises

1. Add a `Triangle`.
2. Implement `io.Writer` to count bytes.

**Graded exercise:** complete [the stub](../../exercises/10-interfaces/interfaces.go), then run `go test ./exercises/10-interfaces`. Compare with [the solution](../../solutions/10-interfaces/interfaces.go) afterwards.

## Challenge Questions

1. Demonstrate the typed-nil problem in ten lines.
2. When is `any` the right choice?

## Further Reading

- [Effective Go: interfaces](https://go.dev/doc/effective_go#interfaces)

## What Comes Next

[Error Handling](../11-error-handling/README.md)
