package main

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type session struct {
	user    string
	expires time.Time
}

type Store struct {
	mu   sync.Mutex
	data map[[32]byte]session // keyed by token hash, so a leaked store holds no usable tokens
}

func (s *Store) Create(user string, now time.Time) string {
	token := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[sha256.Sum256([]byte(token))] = session{user, now.Add(time.Hour)}
	return token
}

func (s *Store) User(token string, now time.Time) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.data[sha256.Sum256([]byte(token))]
	if !ok || !now.Before(v.expires) {
		return "", false
	}
	return v.user, true
}

func (s *Store) Revoke(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, sha256.Sum256([]byte(token)))
}

func cookie(token string) *http.Cookie {
	return &http.Cookie{
		Name: "__Host-session", Value: token, Path: "/", MaxAge: 3600,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
}

func main() {
	store := &Store{data: map[[32]byte]session{}}
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	token := store.Create("ada", now)

	fmt.Println(store.User(token, now))
	fmt.Println(store.User(token, now.Add(2*time.Hour)))
	store.Revoke(token)
	fmt.Println(store.User(token, now))

	c := cookie(token)
	fmt.Println("HttpOnly:", c.HttpOnly, "Secure:", c.Secure)
}
