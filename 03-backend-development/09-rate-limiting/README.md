# 09. Rate Limiting

[Module index](../README.md)

## What You Will Learn

- Token bucket limiting
- Where to apply limits

## Why This Concept Matters

Limits slow password guessing and stop one client using all capacity.

## Core Explanation

A **token bucket** holds up to `capacity` tokens and refills at a fixed rate. Each request takes one; an empty bucket means refuse, usually with status 429 and `Retry-After`. In a real service keep one bucket per account or client address, remove idle ones, and share state (often in Redis) across instances. `golang.org/x/time/rate` is a ready-made limiter.

## Syntax and Fundamentals

```go
if !bucket.Allow(time.Now()) {
	http.Error(w, "too many requests", http.StatusTooManyRequests)
	return
}
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// Bucket is a token bucket: it allows bursts up to capacity and refills steadily.
type Bucket struct {
	mu               sync.Mutex
	tokens, capacity float64
	perSecond        float64
	last             time.Time
}

func NewBucket(capacity, perSecond float64, now time.Time) *Bucket {
	return &Bucket{tokens: capacity, capacity: capacity, perSecond: perSecond, last: now}
}

func (b *Bucket) Allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = min(b.capacity, b.tokens+elapsed*b.perSecond)
		b.last = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func main() {
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	b := NewBucket(2, 1, start)
	for _, after := range []time.Duration{0, 0, 0, time.Second, time.Second, time.Minute} {
		fmt.Println(after, b.Allow(start.Add(after)))
	}
}
```
<!-- end -->

## Code Walkthrough

- Two calls use the initial burst and the third is refused.
- One second refills one token.
- A long pause refills only to capacity.

## Expected Output

<!-- output -->
```text
0s true
0s true
0s false
1s true
1s false
1m0s true
```
<!-- end -->

## Common Mistakes

- A map of buckets that grows forever.
- Trusting `X-Forwarded-For` from anyone.
- One global limit that lets one client block everyone.

## Best Practices

- Limit sign-in by account and by address.
- Tell clients when to retry.

## Real-World Applications

Public APIs and sign-in endpoints.

## Practice Exercises

1. Turn the bucket into HTTP middleware.
2. Keep a bucket per client and evict idle ones.

**Graded exercise:** complete [the stub](../../exercises/40-rate-limiting/ratelimit.go), run `go test ./exercises/40-rate-limiting`, then compare with [the solution](../../solutions/40-rate-limiting/ratelimit.go).

## Challenge Questions

1. How does a fixed window allow double bursts?
2. What happens with limits across five instances?

## Further Reading

- [Package rate](https://pkg.go.dev/golang.org/x/time/rate)

## What Comes Next

PostgreSQL and Redis are next on the [roadmap](../../ROADMAP.md).
