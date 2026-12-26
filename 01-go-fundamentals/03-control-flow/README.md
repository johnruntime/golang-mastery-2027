# 03. Conditionals and Loops

[Module index](../README.md)

## What You Will Learn

- Branch with `if` and `switch`
- Write all forms of `for`
- Use `break` and `continue`

## Why This Concept Matters

Clear control flow keeps the normal path readable and edge cases visible.

## Core Explanation

Go has one loop keyword, `for`. Conditions need no parentheses but braces are mandatory. `switch` cases do not fall through by default. Since Go 1.22, each loop iteration has its own copy of the loop variable.

## Syntax and Fundamentals

```go
if v := compute(); v > 0 { }
for i := 0; i < 10; i++ { }
for condition { }
for { }               // forever
for i := range 10 { } // 0..9
for i, v := range items { }
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import "fmt"

func grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 75:
		return "B"
	case score >= 60:
		return "C"
	default:
		return "F"
	}
}

func main() {
	for i := 1; i <= 3; i++ {
		fmt.Println("attempt", i)
	}

	for i, s := range []int{95, 80, 41} {
		if g := grade(s); g == "F" {
			fmt.Printf("student %d: retake\n", i)
		} else {
			fmt.Printf("student %d: %s\n", i, g)
		}
	}

	n := 1
	for n < 100 {
		n *= 3
	}
	fmt.Println("first power of 3 >= 100:", n)

	for i := range 6 {
		if i%2 == 0 {
			continue
		}
		if i > 3 {
			break
		}
		fmt.Println("odd:", i)
	}
}
```
<!-- end -->

## Code Walkthrough

- A `switch` with no expression replaces long `if/else if` chains.
- `if g := grade(s); ...` limits `g` to the `if` and `else` blocks.
- `continue` skips even numbers; `break` stops at the first odd number above 3.

## Expected Output

<!-- output -->
```text
attempt 1
attempt 2
attempt 3
student 0: A
student 1: B
student 2: retake
first power of 3 >= 100: 243
odd: 1
odd: 3
```
<!-- end -->

## Common Mistakes

- Ordering cases from loose to strict, so the strict case is never reached.
- Expecting `break` inside a `switch` to exit the surrounding loop. Use a label.
- Modifying the `range` value and expecting the slice to change.

## Best Practices

- Return early instead of nesting `else`.
- Prefer `range` over manual indexing.

## Real-World Applications

Retry loops, request routing and state machines are built from these.

## Practice Exercises

1. Print a multiplication table.
2. Count the vowels in a string with `range` and `switch`.

**Graded exercise:** complete [the stub](../../exercises/03-control-flow/controlflow.go), then run `go test ./exercises/03-control-flow`. Compare with [the solution](../../solutions/03-control-flow/controlflow.go) afterwards.

## Challenge Questions

1. What does `range` over a string yield?
2. When is `fallthrough` useful?

## Further Reading

- [Effective Go: control structures](https://go.dev/doc/effective_go#control-structures)

## What Comes Next

[Functions, Multiple Returns, Closures and Defer](../04-functions/README.md)
