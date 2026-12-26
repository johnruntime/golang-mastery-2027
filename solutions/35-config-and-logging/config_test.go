package config

import "testing"

func TestEnvOr(t *testing.T) {
	get := func(k string) string { return map[string]string{"A": "1"}[k] }
	if got := EnvOr(get, "A", "x"); got != "1" {
		t.Errorf("got %q", got)
	}
	if got := EnvOr(get, "B", "x"); got != "x" {
		t.Errorf("got %q", got)
	}
}
