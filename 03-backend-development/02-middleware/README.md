# 02. Middleware

[Module index](../README.md)

## What You Will Learn

- Wrap handlers with shared behaviour
- Control execution order
- Recover from panics

## Why This Concept Matters

Logging, recovery and access checks should be written once, not in every handler.

## Core Explanation

Middleware takes an `http.Handler` and returns another. Code before `next.ServeHTTP` runs on the way in, code after it on the way out. Returning without calling `next` stops the request.

## Syntax and Fundamentals

```go
func m(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Middleware func(http.Handler) http.Handler

// chain applies middleware so that the first one listed runs first.
func chain(h http.Handler, m ...Middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("start", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		fmt.Println("end")
	})
}

func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				fmt.Println("recovered:", v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/boom" {
			panic("something broke")
		}
		fmt.Println("handler")
	})
	h := chain(app, logging, recovery)

	for _, path := range []string{"/", "/boom"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		fmt.Println("status", rec.Code)
	}
}
```
<!-- end -->

## Code Walkthrough

- `logging` is outermost, so its `end` line still prints after a recovered panic.
- `recovery` turns the panic into a 500 without leaking details.

## Expected Output

<!-- output -->
```text
start GET /
handler
end
status 200
start GET /boom
recovered: something broke
end
status 500
```
<!-- end -->

## Common Mistakes

- Forgetting `return` after rejecting a request.
- Expecting recovery to catch panics in goroutines the handler starts.
- Writing headers after the body.

## Best Practices

- Keep each middleware to one job and document the order.

## Real-World Applications

Request IDs, metrics, CORS, authentication and rate limiting.

## Practice Exercises

1. Add a request-ID middleware.
2. Record the status code by wrapping `ResponseWriter`.

**Graded exercise:** complete [the stub](../../exercises/33-middleware/middleware.go), run `go test ./exercises/33-middleware`, then compare with [the solution](../../solutions/33-middleware/middleware.go).

## Challenge Questions

1. What if a panic happens after the response has started?
2. Where should rate limiting sit in the chain?

## Further Reading

- [Package net/http](https://pkg.go.dev/net/http)

## What Comes Next

[Request Validation and Error Responses](../03-validation-and-errors/README.md)
