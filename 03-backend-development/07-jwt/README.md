# 07. Signed Tokens and JWT

[Module index](../README.md)

## What You Will Learn

- How a signed token works
- What must be verified

## Why This Concept Matters

JWTs are widely used and often verified incorrectly.

## Core Explanation

A JWT is `header.payload.signature` in base64. It is **signed, not encrypted**: anyone holding it can read it. The server must fix the algorithm it accepts, check the signature, then check expiry, issuer and audience. A token stays valid until it expires unless you keep a revocation list, so keep lifetimes short. For browser apps, server sessions are often simpler. This code is for learning; in production use a maintained JWT library.

## Syntax and Fundamentals

```go
mac := hmac.New(sha256.New, key)
hmac.Equal(got, want)
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	Subject  string `json:"sub"`
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Expires  int64  `json:"exp"`
}

var (
	enc        = base64.RawURLEncoding
	header     = enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	errInvalid = errors.New("invalid token")
)

func signature(data string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return enc.EncodeToString(mac.Sum(nil))
}

func sign(c Claims, key []byte) (string, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	data := header + "." + enc.EncodeToString(payload)
	return data + "." + signature(data, key), nil
}

// verify accepts only the exact header this program issues, which is stricter
// than the JWT standard requires.
func verify(token string, key []byte, now time.Time) (Claims, error) {
	var c Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != header {
		return c, errInvalid
	}
	if !hmac.Equal([]byte(parts[2]), []byte(signature(parts[0]+"."+parts[1], key))) {
		return c, errInvalid
	}
	payload, err := enc.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &c) != nil {
		return Claims{}, errInvalid
	}
	if c.Issuer != "course" || c.Audience != "api" || now.Unix() >= c.Expires {
		return Claims{}, errInvalid
	}
	return c, nil
}

func main() {
	key := []byte("demo-only-key-use-32-random-bytes")
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	token, err := sign(Claims{"ada", "course", "api", now.Add(15 * time.Minute).Unix()}, key)
	if err != nil {
		fmt.Println(err)
		return
	}

	c, err := verify(token, key, now)
	fmt.Println("valid:", c.Subject, err)

	_, err = verify(token, key, now.Add(time.Hour))
	fmt.Println("expired:", err)

	_, err = verify(token+"x", key, now)
	fmt.Println("tampered:", err)

	none := enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + strings.Split(token, ".")[1] + "."
	_, err = verify(none, key, now)
	fmt.Println("alg none:", err)
}
```
<!-- end -->

## Code Walkthrough

- The header must match exactly, so `alg: none` is refused.
- Claims are used only after the signature is verified.
- Time is passed in, which makes expiry testable.

## Expected Output

<!-- output -->
```text
valid: ada <nil>
expired: invalid token
tampered: invalid token
alg none: invalid token
```
<!-- end -->

## Common Mistakes

- Letting the token choose the algorithm.
- Putting secrets in the payload.
- Short or hard-coded keys.
- No expiry.

## Best Practices

- Load a random key of at least 32 bytes from secret storage.
- Plan key rotation.
- Use asymmetric signatures when others must verify but not issue.

## Real-World Applications

Service-to-service calls and identity providers.

## Practice Exercises

1. Add an issued-at claim.
2. Support two keys for rotation.

**Graded exercise:** complete [the stub](../../exercises/38-jwt/tokens.go), run `go test ./exercises/38-jwt`, then compare with [the solution](../../solutions/38-jwt/tokens.go).

## Challenge Questions

1. Why is signing out hard with stateless tokens?
2. When would you choose a session instead?

## Further Reading

- [RFC 8725: JWT best practices](https://www.rfc-editor.org/rfc/rfc8725)

## What Comes Next

[Authorization](../08-authorization/README.md)
