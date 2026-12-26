# Project: URL Shortener

An HTTP API using only the standard library: routing, validation, concurrency safety, timeouts, graceful shutdown and tests.

## Run it

```bash
go run .
```

In a second terminal:

```bash
curl -i -X POST localhost:8080/links -d '{"url":"https://go.dev"}'
# 201 Created  {"code":"..."}   (the code is random)
curl -i localhost:8080/THE_CODE
# 302 Found, Location: https://go.dev
```

## Test it

```bash
go test -race .
```

## Read the code

| File | Responsibility |
|------|----------------|
| [`main.go`](main.go) | Configuration, server timeouts, graceful shutdown |
| [`server.go`](server.go) | Routes, validation, responses |
| [`store.go`](store.go) | Thread-safe storage |
| [`server_test.go`](server_test.go) | Handler and concurrency tests |

## Limits, on purpose

Data is lost on restart, only one instance can run, and there is no authentication or rate limiting. Do not expose it to the internet as it is: anyone could create links to any site.

## Challenges

1. Define a `LinkStore` interface and add a PostgreSQL implementation.
2. Add link expiry.
3. Add per-client rate limiting.
4. Count redirects without slowing them down.

Then read the [system design case study](../../05-system-design/case-studies/url-shortener.md).
