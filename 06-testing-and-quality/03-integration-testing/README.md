# 03. Integration Testing

[Module index](../README.md)

## What You Will Learn

- Test real parts working together
- Use test servers and temporary directories
- Separate slow tests

## Why This Concept Matters

Units can each pass and still fail when joined.

## Core Explanation

An **integration test** uses real collaborators, such as an HTTP connection, the file system or a database. Make each test set up and clean up its own state. For tests needing external services, use a build tag so they run only on request.

## Syntax and Fundamentals

```go
//go:build integration

package store_test
```

```bash
go test -tags=integration ./...
```

## Practical Code Examples

The program is in [`main.go`](main.go):

<!-- code -->
```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
)

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "hello " + r.PathValue("name")})
	})
	return mux
}

func fetch(client *http.Client, url string) (string, error) {
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", res.StatusCode)
	}
	var body struct{ Message string }
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Message, err
}

func main() {
	srv := httptest.NewServer(handler()) // for demonstration; real servers use http.Server
	defer srv.Close()

	msg, err := fetch(srv.Client(), srv.URL+"/hello/gopher")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg)
}
```
<!-- end -->

Its tests are in [`main_test.go`](main_test.go). Run them with `go test -v .`

<!-- test -->
```go
package main

import (
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(handler())
	t.Cleanup(srv.Close)

	got, err := fetch(srv.Client(), srv.URL+"/hello/ada")
	if err != nil || got != "hello ada" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := fetch(srv.Client(), srv.URL+"/missing"); err == nil {
		t.Error("expected an error for 404")
	}
}
```
<!-- end -->

## Code Walkthrough

- `httptest.NewServer` listens on a local port, so routing and encoding are both exercised.
- `t.Cleanup` closes it when the test ends.

## Expected Output

<!-- output -->
```text
hello gopher
```
<!-- end -->

## Common Mistakes

- Sharing one database state between tests.
- Hard-coded ports.
- Sleeping while waiting for a service to start.

## Best Practices

- Use `t.TempDir` and `t.Context`.
- Run integration tests in CI, even if not on every save.

## Real-World Applications

Verifying SQL against the same database engine used in production.

## Practice Exercises

1. Add a POST route and test it.
2. Put a slow test behind a build tag.

**Graded exercise:** complete [the stub](../../exercises/30-integration-testing/integration.go), run `go test ./exercises/30-integration-testing`, then compare with [the solution](../../solutions/30-integration-testing/integration.go).

## Challenge Questions

1. What does this find that `httptest.NewRecorder` cannot?
2. How would you isolate database tests from each other?

## Further Reading

- [Package httptest](https://pkg.go.dev/net/http/httptest)
- [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints)

## What Comes Next

[Fuzz Testing](../04-fuzz-testing/README.md)
