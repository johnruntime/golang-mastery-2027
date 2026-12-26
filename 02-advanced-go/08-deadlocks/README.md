# 08. Deadlocks

[Module index](../README.md)

## What You Will Learn

- Recognise the common causes of deadlock
- Prevent lock-order deadlocks

## Why This Concept Matters

A deadlocked request never returns and can pile up until the service stops responding.

## Core Explanation

A **deadlock** is goroutines waiting on each other forever. The runtime reports `all goroutines are asleep` only when every goroutine is blocked; in a server, a partial deadlock goes unnoticed. Typical causes: unbuffered send with no receiver, two locks taken in opposite orders, locking a mutex twice.

## Syntax and Fundamentals

```go
ch := make(chan int)
ch <- 1 // fatal error: all goroutines are asleep - deadlock!
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"sync"
)

type account struct {
	id      int
	mu      sync.Mutex
	balance int
}

// transfer always locks the lower id first, so two transfers cannot wait on each other.
func transfer(from, to *account, amount int) {
	first, second := from, to
	if to.id < from.id {
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	from.balance -= amount
	to.balance += amount
}

func main() {
	a := &account{id: 1, balance: 500}
	b := &account{id: 2, balance: 500}

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { transfer(a, b, 2) })
		wg.Go(func() { transfer(b, a, 1) })
	}
	wg.Wait()

	fmt.Println(a.balance, b.balance)
}
```
<!-- end -->

## Code Walkthrough

- Without ordering, one transfer could hold `a` and want `b` while another holds `b` and wants `a`.
- Locking by id removes that cycle.

## Expected Output

<!-- output -->
```text
400 600
```
<!-- end -->

## Common Mistakes

- Calling a method that locks while already holding the same lock.
- Waiting on a `WaitGroup` that nothing will finish.

## Best Practices

- Take locks in one documented order.
- Do not hold a lock while sending on a channel or calling unknown code.
- Add timeouts to tests.

## Real-World Applications

Money transfers and any code that updates two shared objects.

## Practice Exercises

1. Remove the ordering and run the program several times.
2. Transfer from an account to itself. What happens, and how do you fix it?

**Graded exercise:** complete [the stub](../../exercises/21-deadlocks/deadlocks.go), run `go test -race ./exercises/21-deadlocks`, then compare with [the solution](../../solutions/21-deadlocks/deadlocks.go).

## Challenge Questions

1. How would you inspect a hung Go process?
2. Can channels alone deadlock?

## Further Reading

- [Go FAQ: goroutines](https://go.dev/doc/faq#goroutines)
- [Diagnostics](https://go.dev/doc/diagnostics)

## What Comes Next

Build the [link checker](../../09-real-world-projects/01-cli-tool/README.md), then continue with [Context in Depth](../09-context/README.md).
