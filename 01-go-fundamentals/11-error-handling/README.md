# 11. Error Handling

[Module index](../README.md)

## What You Will Learn

- Return and wrap errors
- Inspect them with `errors.Is` and `errors.As`
- Know when to panic

## Why This Concept Matters

Good errors turn a production incident into a five-minute fix.

## Core Explanation

`error` is an interface with one method, `Error() string`. `%w` wraps a cause so callers can still find it. A **sentinel** is a fixed value to compare against; a **typed error** carries data. `panic` is for programmer bugs and unrecoverable states, not expected failures.

## Syntax and Fundamentals

```go
if err != nil {
	return fmt.Errorf("load config: %w", err)
}
errors.Is(err, fs.ErrNotExist)
errors.Join(err1, err2)
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func find(raw string) (string, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return "", &ValidationError{Field: "id"}
	}
	if id != 1 {
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	return "Ada", nil
}

func main() {
	for _, raw := range []string{"1", "2", "x"} {
		name, err := find(raw)
		var invalid *ValidationError
		switch {
		case errors.Is(err, ErrNotFound):
			fmt.Println("404:", err)
		case errors.As(err, &invalid):
			fmt.Println("400: bad field", invalid.Field)
		case err != nil:
			fmt.Println("500:", err)
		default:
			fmt.Println("200:", name)
		}
	}
}
```
<!-- end -->

## Code Walkthrough

- `find` wraps `ErrNotFound` and adds the ID.
- `errors.Is` looks through the wrapping.
- `errors.As` extracts the typed error.

## Expected Output

<!-- output -->
```text
200: Ada
404: user 2: not found
400: bad field id
```
<!-- end -->

## Common Mistakes

- Comparing wrapped errors with `==`.
- Logging and returning the same error at every layer.
- Matching on message text.

## Best Practices

- Add context once per layer, in lower case, without "failed to" chains.
- Never expose internal error text to API clients.

## Real-World Applications

APIs map domain errors to HTTP status codes, as this program does.

## Practice Exercises

1. Read a missing file and detect `fs.ErrNotExist`.
2. Collect several validation errors with `errors.Join`.

**Graded exercise:** complete [the stub](../../exercises/11-error-handling/errorhandling.go), then run `go test ./exercises/11-error-handling`. Compare with [the solution](../../solutions/11-error-handling/errorhandling.go) afterwards.

## Challenge Questions

1. When would you use `%v` instead of `%w`?
2. Where must `recover` be called to work?

## Further Reading

- [Working with errors in Go 1.13](https://go.dev/blog/go1.13-errors)

## What Comes Next

[Packages and Modules](../12-packages-and-modules/README.md)
