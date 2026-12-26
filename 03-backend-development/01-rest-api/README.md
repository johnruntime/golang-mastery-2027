# 01. REST API Design and Routing

[Module index](../README.md)

## What You Will Learn

- Model resources with URLs and methods
- Route with `http.ServeMux`
- Return suitable status codes and paginate

## Why This Concept Matters

A predictable API is easier to use and to change.

## Core Explanation

Name **resources** with nouns and use methods for actions: `GET` reads, `POST` creates, `PUT` replaces, `PATCH` changes part, `DELETE` removes. Common codes: 200, 201, 204, 400, 401, 403, 404, 409, 422, 500. Version the API when a change would break clients. Large lists need pagination. Offset paging is simple; cursor paging stays stable when rows are added.

## Syntax and Fundamentals

```go
mux.HandleFunc("GET /v1/books/{id}", handler)
id := r.PathValue("id")
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
)

type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func routes() http.Handler {
	books := []Book{{1, "Go"}, {2, "SQL"}} // read-only, so no lock is needed
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/books", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, books)
	})
	mux.HandleFunc("GET /v1/books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > len(books) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
			return
		}
		writeJSON(w, http.StatusOK, books[id-1])
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // the client may be gone; nothing left to send
}

func main() {
	h := routes()
	for _, req := range []string{"GET /v1/books", "GET /v1/books/2", "GET /v1/books/9", "DELETE /v1/books"} {
		method, path, _ := strings.Cut(req, " ")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		fmt.Println(req, "->", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
```
<!-- end -->

## Code Walkthrough

- Patterns include the method, so the unregistered `DELETE` gets 405.
- The path value is validated before use.
- `httptest` lets the program call itself without opening a port.

## Expected Output

<!-- output -->
```text
GET /v1/books -> 200 [{"id":1,"title":"Go"},{"id":2,"title":"SQL"}]
GET /v1/books/2 -> 200 {"id":2,"title":"SQL"}
GET /v1/books/9 -> 404 {"error":"book not found"}
DELETE /v1/books -> 405 Method Not Allowed
```
<!-- end -->

## Common Mistakes

- Returning 200 for errors.
- Verbs in URLs such as `/getBooks`.
- Unlimited list responses.

## Best Practices

- Set a maximum page size.
- The standard router is enough for many services; add a library when you need what it lacks.

## Real-World Applications

Every mobile and web backend.

## Practice Exercises

1. Add `POST /v1/books` with a mutex.
2. Add `?page=` and `?size=`.

**Graded exercise:** complete [the stub](../../exercises/32-rest-api/restapi.go), run `go test ./exercises/32-rest-api`, then compare with [the solution](../../solutions/32-rest-api/restapi.go).

## Challenge Questions

1. Which methods are idempotent?
2. When would you choose 404 over 403?

## Further Reading

- [Routing enhancements](https://go.dev/blog/routing-enhancements)
- [Package net/http](https://pkg.go.dev/net/http)

## What Comes Next

[Middleware](../02-middleware/README.md)
