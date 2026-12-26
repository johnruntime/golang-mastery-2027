# Project: Concurrent Link Checker

A command-line tool that checks many URLs at once. It combines a worker pool, contexts, timeouts, exit codes and tests against a local test server.

```bash
go run . https://go.dev https://go.dev/doc
go test -race .
```

It exits with `0` when every link works, `1` when any fails and `2` on wrong usage. Only check sites you are allowed to request.

## Challenges

1. Add a `-workers` flag using the `flag` package, and reject values below 1.
2. Read URLs from a file.
3. Print results as JSON.
4. Retry temporary failures with a delay.
