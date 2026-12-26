package main

import (
	"crypto/rand"
	"sync"
)

// Store keeps links in memory. It is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	links map[string]string
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{links: make(map[string]string)}
}

// Save stores target under a new random code.
func (s *Store) Save(target string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		code := rand.Text()[:8]
		if _, taken := s.links[code]; !taken {
			s.links[code] = target
			return code
		}
	}
}

// Lookup returns the target for code.
func (s *Store) Lookup(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target, ok := s.links[code]
	return target, ok
}
