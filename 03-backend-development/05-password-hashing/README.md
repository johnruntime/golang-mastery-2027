# 05. Password Hashing

[Module index](../README.md)

## What You Will Learn

- Why passwords are hashed, not encrypted
- Salts, work factors and constant-time comparison

## Why This Concept Matters

Databases leak. Well-hashed passwords are far harder to recover.

## Core Explanation

A password hash is deliberately slow and one-way. A random **salt** per user makes equal passwords produce different hashes. The **work factor** (here, iterations) sets the cost and should rise as hardware improves. PBKDF2 is in the standard library. Argon2id and bcrypt are in `golang.org/x/crypto` and are common choices too; Argon2id also costs attackers memory. Never use plain SHA-256.

## Syntax and Fundamentals

```go
key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
subtle.ConstantTimeCompare(a, b) == 1
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log"
)

const (
	iterations = 600_000 // OWASP's figure for PBKDF2-HMAC-SHA256 when this was written
	keyLen     = 32
)

type Hash struct {
	Salt, Key  []byte
	Iterations int // stored so the cost can be raised later
}

func hashPassword(password string) (Hash, error) {
	salt := make([]byte, 16)
	rand.Read(salt) // never returns an error since Go 1.24
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLen)
	return Hash{salt, key, iterations}, err
}

func (h Hash) Matches(password string) bool {
	key, err := pbkdf2.Key(sha256.New, password, h.Salt, h.Iterations, len(h.Key))
	return err == nil && subtle.ConstantTimeCompare(key, h.Key) == 1
}

func main() {
	first, err := hashPassword("correct horse battery staple")
	if err != nil {
		log.Fatal(err)
	}
	second, err := hashPassword("correct horse battery staple")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("right password:", first.Matches("correct horse battery staple"))
	fmt.Println("wrong password:", first.Matches("Tr0ub4dor&3"))
	fmt.Println("same password, same key:", subtle.ConstantTimeCompare(first.Key, second.Key) == 1)
}
```
<!-- end -->

## Code Walkthrough

- Each hash gets its own salt, so the two keys differ.
- The iteration count is stored with the hash.
- Comparison does not stop at the first different byte.

## Expected Output

<!-- output -->
```text
right password: true
wrong password: false
same password, same key: false
```
<!-- end -->

## Common Mistakes

- Fast hashes for passwords.
- A single salt for everyone.
- Logging passwords.
- Accepting passwords of unlimited size.

## Best Practices

- Allow long passphrases and password managers.
- Rate limit sign-in.
- Give the same message for unknown user and wrong password.

## Real-World Applications

Every account system that does not delegate sign-in to an identity provider.

## Practice Exercises

1. Encode the hash, salt and iterations into one string.
2. Re-hash at sign-in when the stored cost is too low.

**Graded exercise:** complete [the stub](../../exercises/36-password-hashing/passwords.go), run `go test ./exercises/36-password-hashing`, then compare with [the solution](../../solutions/36-password-hashing/passwords.go).

## Challenge Questions

1. Why does a salt not need to be secret?
2. How could response time reveal which emails are registered?

## Further Reading

- [OWASP password storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- [Package crypto/pbkdf2](https://pkg.go.dev/crypto/pbkdf2)

## What Comes Next

[Sessions and Cookies](../06-sessions/README.md)
