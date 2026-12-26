package races

import "sync"

// Tickets sells a limited number of tickets and is safe for concurrent use.
type Tickets struct {
	mu   sync.Mutex
	Left int
}

// Buy sells one ticket, reporting false when sold out.
func (t *Tickets) Buy() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Left == 0 {
		return false
	}
	t.Left--
	return true
}
