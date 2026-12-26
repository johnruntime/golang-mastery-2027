package ratelimit

// Limiter allows at most Max calls per key. It need not be concurrency-safe.
type Limiter struct {
	Max  int
	used map[string]int
}

// Allow records a call for key and reports whether it is within the limit.
func (l *Limiter) Allow(key string) bool {
	if l.used == nil {
		l.used = map[string]int{}
	}
	if l.used[key] >= l.Max {
		return false
	}
	l.used[key]++
	return true
}
