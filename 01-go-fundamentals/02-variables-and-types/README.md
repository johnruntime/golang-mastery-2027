# 02. Variables, Constants, Types and Operators

[Module index](../README.md)

## What You Will Learn

- Declare variables and constants
- Use the basic types and their zero values
- Convert between types explicitly
- Use arithmetic, comparison and logical operators

## Why This Concept Matters

Go is statically typed. Type mistakes are caught when compiling, not in production.

## Core Explanation

Basic types are `bool`, `string`, signed and unsigned integers (`int`, `int64`, `uint8`...), `float32`, `float64`, `byte` (same as `uint8`) and `rune` (same as `int32`, one Unicode code point). A variable without a value gets its **zero value**: `0`, `false`, `""` or `nil`. Strings are read-only bytes, usually UTF-8.

## Syntax and Fundamentals

```go
var a int          // 0
var b = "go"       // type inferred
c := 3.5           // short form, inside functions only
const max = 100    // untyped constant
x := float64(a)    // conversion is always explicit
```

Operators: `+ - * / %`, `== != < <= > >=`, `&& || !`, and bitwise `& | ^ &^ << >>`.

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"strconv"
)

const taxRate = 0.17

func main() {
	var quantity int = 3
	price := 49.5
	var note string // zero value: ""

	subtotal := float64(quantity) * price
	total := subtotal * (1 + taxRate)
	fmt.Printf("subtotal=%.2f total=%.2f note=%q\n", subtotal, total, note)

	fmt.Println("7/2 =", 7/2, "remainder", 7%2, "float:", 7.0/2)

	var small uint8 = 255
	small++
	fmt.Println("uint8 255+1 =", small)

	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	word := "héllo"
	fmt.Println("bytes:", len(word), "runes:", len([]rune(word)))
}
```
<!-- end -->

## Code Walkthrough

- `float64(quantity)` is required: Go will not multiply an `int` by a `float64`.
- `7/2` is integer division and drops the fraction.
- A `uint8` wraps from 255 to 0 without any error.
- `strconv.Atoi` parses text and reports failure through `err`.
- `é` takes two bytes, so byte length and rune count differ.

## Expected Output

<!-- output -->
```text
subtotal=148.50 total=173.74 note=""
7/2 = 3 remainder 1 float: 3.5
uint8 255+1 = 0
42 <nil>
bytes: 6 runes: 5
```
<!-- end -->

## Common Mistakes

- `string(65)` gives `"A"`, not `"65"`. Use `strconv.Itoa`.
- Comparing floats with `==` after arithmetic.
- Using floats for money. Store integer cents.
- Accidentally shadowing a variable with `:=` inside a block.

## Best Practices

- Use `int` unless a size is required by a format or protocol.
- Prefer `:=` for locals and `var` when the zero value is what you want.

## Real-World Applications

Parsing configuration and request parameters is mostly `strconv` plus validation.

## Practice Exercises

1. Convert seconds into hours, minutes and seconds.
2. Parse `"3.14"` with `strconv.ParseFloat`.

**Graded exercise:** complete [the stub](../../exercises/02-variables-and-types/variablesandtypes.go), then run `go test ./exercises/02-variables-and-types`. Compare with [the solution](../../solutions/02-variables-and-types/variablesandtypes.go) afterwards.

## Challenge Questions

1. What does `fmt.Println(0.1+0.2 == 0.3)` print when both sides are `float64` variables, and why?
2. Why can an untyped constant be used as both `int` and `float64`?

## Further Reading

- [Spec: types](https://go.dev/ref/spec#Types)
- [Strings, bytes, runes](https://go.dev/blog/strings)

## What Comes Next

[Conditionals and Loops](../03-control-flow/README.md)
