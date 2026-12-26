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
