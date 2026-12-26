package config

import "cmp"

// EnvOr returns get(key), or fallback when it is empty.
func EnvOr(get func(string) string, key, fallback string) string {
	return cmp.Or(get(key), fallback)
}
