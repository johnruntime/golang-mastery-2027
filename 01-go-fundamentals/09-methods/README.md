# 09. Methods and Receivers

[Module index](../README.md)

## What You Will Learn

- Attach methods to types
- Choose a receiver kind
- Implement `String()`

## Why This Concept Matters

Methods keep data and behaviour together and are how types satisfy interfaces.

## Core Explanation

A method is a function with a **receiver**. A pointer receiver can change the value; a value receiver gets a copy. The method set of `T` holds value-receiver methods only, while `*T` holds both.

## Syntax and Fundamentals

```go
type ID int
func (id ID) Valid() bool { return id > 0 }
func (u *User) Rename(n string) { u.Name = n }
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"strings"
)

type Stack struct{ items []string }

func (s *Stack) Push(v string) { s.items = append(s.items, v) }

func (s *Stack) Pop() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}

func (s Stack) String() string { return "[" + strings.Join(s.items, " ") + "]" }

func main() {
	var s Stack // zero value is ready to use
	s.Push("a")
	s.Push("b")
	fmt.Println(s)

	v, ok := s.Pop()
	fmt.Println(v, ok, s)
}
```
<!-- end -->

## Code Walkthrough

- `Push` and `Pop` use pointers because they modify the slice header.
- `String` has a value receiver, so `fmt.Println` calls it for both `Stack` and `*Stack`.

## Expected Output

<!-- output -->
```text
[a b]
b true [a]
```
<!-- end -->

## Common Mistakes

- Using a value receiver to mutate, so the change is lost.
- Copying a struct that contains a `sync.Mutex`.

## Best Practices

- Use one receiver kind per type where possible.
- Keep receiver names short and consistent.

## Real-World Applications

Services such as `func (s *Server) ServeHTTP` are methods.

## Practice Exercises

1. Turn the stack into a queue.
2. Add `Len` and `Peek`.

**Graded exercise:** complete [the stub](../../exercises/09-methods/methods.go), then run `go test ./exercises/09-methods`. Compare with [the solution](../../solutions/09-methods/methods.go) afterwards.

## Challenge Questions

1. Why can `s.Push` be called on an addressable `Stack` value?
2. Why does `String()` with a pointer receiver change what `Println(s)` shows?

## Further Reading

- [Go FAQ: values or pointers](https://go.dev/doc/faq#methods_on_values_or_pointers)

## What Comes Next

[Interfaces](../10-interfaces/README.md)
