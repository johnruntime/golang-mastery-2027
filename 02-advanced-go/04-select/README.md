# 04. Select, Timeouts and Cancellation

[Module index](../README.md)

## What You Will Learn

- Wait on several channels with `select`
- Add timeouts
- Cancel work with `context`

## Why This Concept Matters

Real services must give up on slow dependencies.

## Core Explanation

`select` blocks until one case can proceed; if several can, it picks one at random. A `default` case makes it non-blocking. A `context.Context` carries a deadline and cancellation signal through function calls.

## Syntax and Fundamentals

```go
select {
case v := <-in:
case out <- x:
case <-ctx.Done():
default:
}
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, delay time.Duration) <-chan string {
	out := make(chan string, 1) // buffered so the worker never gets stuck
	go func() {
		select {
		case <-time.After(delay):
			out <- "done"
		case <-ctx.Done():
		}
	}()
	return out
}

func wait(delay time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	select {
	case msg := <-worker(ctx, delay):
		return msg
	case <-ctx.Done():
		return ctx.Err().Error()
	}
}

func main() {
	fmt.Println(wait(10 * time.Millisecond))
	fmt.Println(wait(2 * time.Second))

	empty := make(chan int)
	select {
	case v := <-empty:
		fmt.Println(v)
	default:
		fmt.Println("nothing ready")
	}
}
```
<!-- end -->

## Code Walkthrough

- The fast worker replies before the 100 ms deadline.
- The slow one does not, so the deadline case wins and the worker exits.
- `default` runs because nothing is ready.

## Expected Output

<!-- output -->
```text
done
context deadline exceeded
nothing ready
```
<!-- end -->

## Common Mistakes

- Forgetting `cancel`.
- A busy loop around `select` with `default`.
- Storing a context in a struct.

## Best Practices

- Pass `ctx` as the first parameter.
- Check cancellation in long loops.

## Real-World Applications

Request deadlines for database and HTTP calls.

## Practice Exercises

1. Fetch from two fake servers and use the first reply.
2. Add a ticker that prints progress.

**Graded exercise:** complete [the stub](../../exercises/17-select/selecting.go), run `go test -race ./exercises/17-select`, then compare with [the solution](../../solutions/17-select/selecting.go).

## Challenge Questions

1. What does `context.Cause` add?
2. Why is the worker's channel buffered?

## Further Reading

- [Go concurrency patterns: context](https://go.dev/blog/context)

## What Comes Next

Worker pools, fan-in and fan-out, and deadlocks come next. See the [roadmap](../../ROADMAP.md).
