# 06. Sessions and Cookies

[Module index](../README.md)

## What You Will Learn

- Issue, check and revoke sessions
- Set safe cookie attributes

## Why This Concept Matters

After sign-in, the server must recognise the user without asking for the password again.

## Core Explanation

A **session** is a random, unguessable token that points to state on the server. It can be revoked instantly. `HttpOnly` hides the cookie from scripts, `Secure` sends it only over HTTPS, and `SameSite` limits cross-site sending. Cookie-based apps also need protection against cross-site request forgery; Go 1.25 added `http.CrossOriginProtection`.

## Syntax and Fundamentals

```go
token := rand.Text()
http.SetCookie(w, cookie)
protected := http.NewCrossOriginProtection().Handler(mux)
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- Only the token's hash is stored.
- Expiry is checked on the server, not trusted to the browser.
- Revoking removes access at once.

## Expected Output

<!-- output -->
```text
ada true
 false
 false
HttpOnly: true Secure: true
```
<!-- end -->

## Common Mistakes

- Tokens from `math/rand`.
- Tokens in URLs.
- Keeping the same token after sign-in.
- Changing data on `GET`.

## Best Practices

- Issue a new token at sign-in.
- Use a shared store when running several instances.

## Real-World Applications

Web applications with browser clients.

## Practice Exercises

1. Add a sign-out handler that revokes and clears the cookie.
2. Delete expired sessions periodically.

**Graded exercise:** complete [the stub](../../exercises/37-sessions/sessions.go), run `go test ./exercises/37-sessions`, then compare with [the solution](../../solutions/37-sessions/sessions.go).

## Challenge Questions

1. Why is `SameSite` alone not a complete CSRF defence?
2. What is session fixation?

## Further Reading

- [OWASP session management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

## What Comes Next

[Signed Tokens and JWT](../07-jwt/README.md)
