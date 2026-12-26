# 01. Unit and Table-Driven Tests

[Module index](../README.md)

## What You Will Learn

- Write tests with the `testing` package
- Use table-driven tests and subtests
- Measure coverage

## Why This Concept Matters

Tests let you change code without fear.

## Core Explanation

A test is a `TestXxx(t *testing.T)` function in a `_test.go` file. `t.Errorf` reports a failure and continues; `t.Fatalf` stops that test. A **table** lists cases as data, and `t.Run` names each one. Test the boundaries, where bugs usually live.

## Syntax and Fundamentals

```bash
go test ./...
go test -v -run 'TestShipping/negative'
go test -cover
go test -coverprofile=cover.out && go tool cover -html=cover.out
```

## Practical Code Examples

The program is in [`main.go`](main.go):

<!-- code -->
```go
package main

import (
	"errors"
	"fmt"
)

var errNegative = errors.New("negative amount")

// shipping returns the fee in cents for an order total in cents.
func shipping(total int) (int, error) {
	switch {
	case total < 0:
		return 0, errNegative
	case total >= 5000:
		return 0, nil
	default:
		return 499, nil
	}
}

func main() {
	fmt.Println(shipping(1000))
	fmt.Println(shipping(5000))
	fmt.Println(shipping(-1))
}
```
<!-- end -->

Its tests are in [`main_test.go`](main_test.go). Run them with `go test -v .`

<!-- test -->
```go
package main

import (
	"errors"
	"testing"
)

func TestShipping(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		want    int
		wantErr error
	}{
		{"empty order", 0, 499, nil},
		{"just below free", 4999, 499, nil},
		{"free boundary", 5000, 0, nil},
		{"negative", -1, 0, errNegative},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shipping(tt.total)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("shipping(%d) = %d, want %d", tt.total, got, tt.want)
			}
		})
	}
}
```
<!-- end -->

## Code Walkthrough

- Each row is one behaviour, including both sides of the 5000 boundary.
- `errors.Is` checks the error without comparing text.

## Expected Output

<!-- output -->
```text
499 <nil>
0 <nil>
0 negative amount
```
<!-- end -->

## Common Mistakes

- Testing only the successful path.
- Treating a coverage percentage as proof of correctness.
- Tests that depend on each other's order.

## Best Practices

- Write failure messages that show input, got and want.
- Use `t.Helper` in assertion functions.

## Real-World Applications

Pricing, validation and permission rules.

## Practice Exercises

1. Add a case for a very large total.
2. Write an `assertEqual` helper.

**Graded exercise:** complete [the stub](../../exercises/28-unit-testing/unit.go), run `go test ./exercises/28-unit-testing`, then compare with [the solution](../../solutions/28-unit-testing/unit.go).

## Challenge Questions

1. When is `t.Parallel` safe?
2. What can full coverage still miss?

## Further Reading

- [Package testing](https://pkg.go.dev/testing)
- [Table-driven tests](https://go.dev/wiki/TableDrivenTests)

## What Comes Next

[Mocking with Interfaces](../02-mocking/README.md)
