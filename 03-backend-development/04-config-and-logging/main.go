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
