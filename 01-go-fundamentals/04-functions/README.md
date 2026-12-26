# 04. Functions, Multiple Returns, Closures and Defer

[Module index](../README.md)

## What You Will Learn

- Return several values
- Write variadic functions and closures
- Schedule cleanup with `defer`

## Why This Concept Matters

The `(result, error)` pair is the backbone of Go code.

## Core Explanation

Functions are values: you can store, pass and return them. A **closure** keeps access to variables from the scope that created it. `defer` runs a call when the surrounding function returns, in last-in, first-out order. Its arguments are evaluated immediately.

## Syntax and Fundamentals

```go
func name(a, b int, rest ...string) (int, error)
f := func(x int) int { return x * 2 }
defer file.Close()
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func sum(nums ...int) (total int) {
	for _, n := range nums {
		total += n
	}
	return total
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	if q, err := divide(10, 4); err == nil {
		fmt.Println("quotient:", q)
	}
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("sum:", sum(1, 2, 3), sum([]int{4, 5}...))

	next := counter()
	next()
	fmt.Println("counter:", next())

	defer fmt.Println("deferred first, runs last")
	defer fmt.Println("deferred second, runs first")
	fmt.Println("end of main")
}
```
<!-- end -->

## Code Walkthrough

- `divide` reports failure as a value instead of throwing.
- `[]int{4, 5}...` spreads a slice into a variadic parameter.
- `count` survives after `counter` returns because the closure refers to it.
- The two deferred lines print in reverse order.

## Expected Output

<!-- output -->
```text
quotient: 2.5
error: division by zero
sum: 6 9
counter: 2
end of main
deferred second, runs first
deferred first, runs last
```
<!-- end -->

## Common Mistakes

- Ignoring a returned error with `_`.
- Deferring inside a long loop, so resources stay open until the function ends.
- Expecting deferred calls to run after `os.Exit`. They do not.

## Best Practices

- Put `error` last.
- Use named results only when they clarify the signature.

## Real-World Applications

HTTP middleware is a function that takes a handler and returns a closure around it.

## Practice Exercises

1. Write `apply(nums []int, f func(int) int) []int`.
2. Time a function using `defer` and `time.Since`.

**Graded exercise:** complete [the stub](../../exercises/04-functions/functions.go), then run `go test ./exercises/04-functions`. Compare with [the solution](../../solutions/04-functions/functions.go) afterwards.

## Challenge Questions

1. What does `defer fmt.Println(x)` print if `x` changes afterwards?
2. How can a deferred closure change a named result?

## Further Reading

- [Defer, panic, and recover](https://go.dev/blog/defer-panic-and-recover)

## What Comes Next

[Arrays and Slices](../05-arrays-and-slices/README.md)
