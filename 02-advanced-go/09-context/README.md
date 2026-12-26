# 09. Context in Depth

[Module index](../README.md)

## What You Will Learn

- Understand how cancellation flows down a context tree
- Report why work was cancelled
- Use context values sparingly

## Why This Concept Matters

Without cancellation, a server keeps working for clients that have already left.

## Core Explanation

Contexts form a tree: cancelling a parent cancels all its children, never the reverse. `Err` says *that* it ended (`Canceled` or `DeadlineExceeded`); `context.Cause` can say *why*. Values carry request-scoped data such as a trace ID, not optional function parameters.

## Syntax and Fundamentals

```go
ctx, cancel := context.WithTimeout(parent, time.Second)
defer cancel()
ctx, cancelCause := context.WithCancelCause(parent)
context.WithoutCancel(ctx) // keeps values, drops cancellation
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"context"
	"errors"
	"fmt"
)

type ctxKey struct{} // private type: no other package can collide with it

var errShuttingDown = errors.New("shutting down")

func handle(ctx context.Context) error {
	id, _ := ctx.Value(ctxKey{}).(string)
	<-ctx.Done() // stands in for slow work that respects cancellation
	return fmt.Errorf("request %s: %w", id, ctx.Err())
}

func main() {
	root, cancelRoot := context.WithCancelCause(context.Background())
	ctx := context.WithValue(root, ctxKey{}, "r-1")

	done := make(chan error)
	go func() { done <- handle(ctx) }()

	cancelRoot(errShuttingDown)
	err := <-done

	fmt.Println(err)
	fmt.Println("is canceled:", errors.Is(err, context.Canceled))
	fmt.Println("cause:", context.Cause(ctx))

	detached := context.WithoutCancel(ctx)
	fmt.Println("detached error:", detached.Err())
}
```
<!-- end -->

## Code Walkthrough

- `handle` receives a child of `root`, so cancelling `root` stops it.
- The error still matches `context.Canceled` through `%w`.
- `WithoutCancel` suits follow-up work that must finish, and needs its own timeout.

## Expected Output

<!-- output -->
```text
request r-1: context canceled
is canceled: true
cause: shutting down
detached error: <nil>
```
<!-- end -->

## Common Mistakes

- Not calling `cancel`.
- Using a string as a value key.
- Passing a nil context.

## Best Practices

- Make `ctx` the first parameter.
- Use `r.Context()` inside HTTP handlers.

## Real-World Applications

Passing request deadlines to `database/sql` with `QueryContext`.

## Practice Exercises

1. Add `context.AfterFunc` to log on cancellation.
2. Give a child a longer timeout than its parent and observe which wins.

**Graded exercise:** complete [the stub](../../exercises/22-context/contexts.go), run `go test ./exercises/22-context`, then compare with [the solution](../../solutions/22-context/contexts.go).

## Challenge Questions

1. Why should the key type be unexported?
2. When is `WithoutCancel` dangerous?

## Further Reading

- [Package context](https://pkg.go.dev/context)

## What Comes Next

[Generics](../10-generics/README.md)
