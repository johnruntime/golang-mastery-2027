# 02. Mocking with Interfaces

[Module index](../README.md)

## What You Will Learn

- Replace dependencies with test doubles
- Control time and failures

## Why This Concept Matters

Tests should not send real email or depend on the clock.

## Core Explanation

Accept a small interface or function, and pass a fake in tests. A **fake** is a working stand-in that records calls or returns chosen errors. Generated mock libraries exist, but a hand-written fake is often enough.

## Syntax and Fundamentals

```go
type Clock func() time.Time
func NewService(m Mailer, now Clock) *Service
```

## Practical Code Examples

The program is in [`main.go`](main.go):

<!-- code -->
```go
package main

import (
	"context"
	"fmt"
)

// Mailer is declared here, by the code that uses it.
type Mailer interface {
	Send(ctx context.Context, to, subject string) error
}

func register(ctx context.Context, m Mailer, email string) error {
	if email == "" {
		return fmt.Errorf("register: email required")
	}
	if err := m.Send(ctx, email, "Welcome"); err != nil {
		return fmt.Errorf("register: %w", err)
	}
	return nil
}

type consoleMailer struct{}

func (consoleMailer) Send(_ context.Context, to, subject string) error {
	fmt.Println("send:", to, subject)
	return nil
}

func main() {
	fmt.Println(register(context.Background(), consoleMailer{}, "ada@example.com"))
}
```
<!-- end -->

Its tests are in [`main_test.go`](main_test.go). Run them with `go test -v .`

<!-- test -->
```go
package main

import (
	"context"
	"errors"
	"testing"
)

type fakeMailer struct {
	sent []string
	err  error
}

func (f *fakeMailer) Send(_ context.Context, to, _ string) error {
	f.sent = append(f.sent, to)
	return f.err
}

func TestRegister(t *testing.T) {
	fake := &fakeMailer{}
	if err := register(t.Context(), fake, "a@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(fake.sent) != 1 || fake.sent[0] != "a@example.com" {
		t.Errorf("sent = %v", fake.sent)
	}

	down := errors.New("smtp down")
	if err := register(t.Context(), &fakeMailer{err: down}, "a@example.com"); !errors.Is(err, down) {
		t.Errorf("err = %v", err)
	}
}
```
<!-- end -->

## Code Walkthrough

- `register` depends on `Mailer`, not on a concrete email client.
- The fake records recipients and can simulate an outage.

## Expected Output

<!-- output -->
```text
send: ada@example.com Welcome
<nil>
```
<!-- end -->

## Common Mistakes

- Mocking types you do not own instead of wrapping them.
- Asserting every internal call, so refactoring breaks tests.

## Best Practices

- Check outcomes first, interactions only when they matter.

## Real-World Applications

Payment gateways, email and third-party APIs.

## Practice Exercises

1. Assert that nothing is sent for an empty email.
2. Inject a clock into a token expiry check.

**Graded exercise:** complete [the stub](../../exercises/29-mocking/mocking.go), run `go test ./exercises/29-mocking`, then compare with [the solution](../../solutions/29-mocking/mocking.go).

## Challenge Questions

1. What is the difference between a stub, a fake and a mock?
2. What can a fake hide that an integration test would find?

## Further Reading

- [Effective Go: interfaces](https://go.dev/doc/effective_go#interfaces)

## What Comes Next

[Integration Testing](../03-integration-testing/README.md)
