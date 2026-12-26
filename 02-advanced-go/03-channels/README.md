# 03. Channels

[Module index](../README.md)

## What You Will Learn

- Send and receive values
- Tell buffered from unbuffered
- Close channels and build a pipeline

## Why This Concept Matters

Channels pass data between goroutines and synchronise them at the same time.

## Core Explanation

An **unbuffered** channel makes the sender wait for a receiver. A **buffered** channel accepts sends until it is full. The sender closes a channel to say no more values are coming. Receiving from a closed, empty channel returns the zero value immediately.

## Syntax and Fundamentals

```go
ch := make(chan int)     // unbuffered
bf := make(chan int, 10) // buffered
ch <- 1                  // send
v, ok := <-ch            // receive
close(ch)
for v := range ch {}     // until closed
```

`<-chan T` is receive-only and `chan<- T` is send-only.

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import "fmt"

func generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * 2
		}
	}()
	return out
}

func main() {
	for v := range double(generate(4)) {
		fmt.Println(v)
	}

	buffered := make(chan string, 2)
	buffered <- "a" // does not block
	buffered <- "b"
	close(buffered)
	fmt.Println(<-buffered, <-buffered)

	v, ok := <-buffered
	fmt.Printf("%q %v\n", v, ok)
}
```
<!-- end -->

## Code Walkthrough

- `generate` and `double` form a pipeline; each stage closes its output.
- The buffered channel holds two values with no receiver.
- `ok` is `false` once the channel is closed and drained.

## Expected Output

<!-- output -->
```text
2
4
6
8
a b
"" false
```
<!-- end -->

## Common Mistakes

- Sending on a closed channel, which panics.
- Closing from the receiver side.
- Abandoning a pipeline early, which leaves senders blocked forever.

## Best Practices

- The goroutine that sends owns the channel and closes it.
- Do not use a bigger buffer to hide a design problem.

## Real-World Applications

Processing pipelines for logs, images or imports.

## Practice Exercises

1. Add a filter stage that keeps multiples of four.
2. Merge two channels into one (fan-in).

**Graded exercise:** complete [the stub](../../exercises/16-channels/channels.go), run `go test -race ./exercises/16-channels`, then compare with [the solution](../../solutions/16-channels/channels.go).

## Challenge Questions

1. What happens when you receive from a nil channel?
2. How would you stop a pipeline early?

## Further Reading

- [Pipelines and cancellation](https://go.dev/blog/pipelines)

## What Comes Next

[Select, Timeouts and Cancellation](../04-select/README.md)
