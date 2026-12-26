# 07. Race Conditions and Atomics

[Module index](../README.md)

## What You Will Learn

- Recognise data races and logic races
- Use the race detector
- Choose between atomics and mutexes

## Why This Concept Matters

Race bugs can sell the same ticket twice and rarely show up on your own machine.

## Core Explanation

A **data race** is two goroutines accessing the same memory at once, with at least one writing and no synchronisation. A **race condition** is wider: the result depends on timing. Making each read and write safe is not enough if the check and the update are separate steps.

## Syntax and Fundamentals

```go
var n atomic.Int64
n.Add(1)
n.Load()
```

```bash
go test -race ./...
go run -race .
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type once struct {
	mu      sync.Mutex
	balance int
}

// withdraw checks and updates under one lock.
func (o *once) withdraw(amount int) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.balance < amount {
		return false
	}
	o.balance -= amount
	return true
}

func main() {
	var hits atomic.Int64
	var succeeded atomic.Int64
	account := &once{balance: 100}
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			hits.Add(1)
			if account.withdraw(10) {
				succeeded.Add(1)
			}
		})
	}
	wg.Wait()

	fmt.Println("hits:", hits.Load())
	fmt.Println("withdrawals:", succeeded.Load(), "balance:", account.balance)
}
```
<!-- end -->

## Code Walkthrough

- `atomic.Int64` is enough for independent counters.
- `withdraw` holds one lock across the check and the subtraction, so exactly ten succeed.

## Expected Output

<!-- output -->
```text
hits: 50
withdrawals: 10 balance: 0
```
<!-- end -->

## Common Mistakes

- Locking the check and the update separately.
- Believing a passing race detector proves there is no race. It only sees code that ran.

## Best Practices

- Run tests with `-race` in CI.
- Use atomics for single values and mutexes for invariants.

## Real-World Applications

Inventory, bank balances and rate limits.

## Practice Exercises

1. Split `withdraw` into two locked methods and explain the bug.
2. Add `Refund`.

**Graded exercise:** complete [the stub](../../exercises/20-race-conditions/races.go), run `go test -race ./exercises/20-race-conditions`, then compare with [the solution](../../solutions/20-race-conditions/races.go).

## Challenge Questions

1. Why can a program with no data race still be wrong?
2. How do you prevent this across several server instances?

## Further Reading

- [Data race detector](https://go.dev/doc/articles/race_detector)
- [Package sync/atomic](https://pkg.go.dev/sync/atomic)

## What Comes Next

[Deadlocks](../08-deadlocks/README.md)
