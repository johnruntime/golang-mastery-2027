# 04. Configuration and Structured Logging

[Module index](../README.md)

## What You Will Learn

- Load and validate configuration
- Log with `log/slog`
- Keep secrets out of logs

## Why This Concept Matters

Bad configuration should stop startup, and logs are often all you have during an incident.

## Core Explanation

Read settings from the environment, validate them once, and pass a struct to the code that needs it. **Structured logs** are key-value records that machines can search. A type that implements `LogValue` decides what gets logged.

## Syntax and Fundamentals

```go
logger.Info("request", "method", r.Method, "status", 200)
log := logger.With("request_id", id)
```

## Practical Code Examples

The program is in [`main.go`](main.go). Run it with `go run .`

<!-- code -->
```go
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

type Config struct {
	Port  int
	DBURL string
}

// load takes a lookup function so tests do not need real environment variables.
func load(get func(string) string) (Config, error) {
	cfg := Config{Port: 8080, DBURL: get("DATABASE_URL")}
	if raw := get("PORT"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("PORT %q is not a valid port", raw)
		}
		cfg.Port = p
	}
	if cfg.DBURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}

// LogValue keeps the secret out of logs.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(slog.Int("port", c.Port), slog.String("db_url", "REDACTED"))
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				return slog.Attr{} // removed only to keep this output repeatable
			}
			return a
		},
	}))

	env := map[string]string{"DATABASE_URL": "postgres://user:pass@localhost/app", "PORT": "9000"}
	cfg, err := load(func(k string) string { return env[k] })
	if err != nil {
		logger.Error("bad config", "err", err)
		return
	}
	logger.Info("starting", "config", cfg)

	if _, err := load(func(string) string { return "" }); err != nil {
		logger.Error("bad config", "err", err.Error())
	}
}
```
<!-- end -->

## Code Walkthrough

- `load` receives the lookup function, which in a real program is `os.Getenv`.
- The password never appears because of `LogValue`. Printing `cfg` with `fmt` would still show it.

## Expected Output

<!-- output -->
```text
{"level":"INFO","msg":"starting","config":{"port":9000,"db_url":"REDACTED"}}
{"level":"ERROR","msg":"bad config","err":"DATABASE_URL is required"}
```
<!-- end -->

## Common Mistakes

- Reading environment variables all over the code.
- Logging tokens, passwords or whole request bodies.
- Committing `.env` files.

## Best Practices

- Fail fast on missing settings.
- Log an event once, at the layer that handles it.

## Real-World Applications

Any service deployed to more than one environment.

## Practice Exercises

1. Add a configurable log level.
2. Add a timeout setting with `time.ParseDuration`.

**Graded exercise:** complete [the stub](../../exercises/35-config-and-logging/config.go), run `go test ./exercises/35-config-and-logging`, then compare with [the solution](../../solutions/35-config-and-logging/config.go).

## Challenge Questions

1. Where should production secrets live?
2. Why not use global configuration?

## Further Reading

- [Structured logging with slog](https://go.dev/blog/slog)

## What Comes Next

See graceful shutdown in the [URL shortener](../../09-real-world-projects/02-url-shortener/README.md). Authentication is next on the [roadmap](../../ROADMAP.md).
