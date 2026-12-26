package config

// EnvOr returns get(key), or fallback when it is empty.
func EnvOr(get func(string) string, key, fallback string) string {
	return "" // TODO
}
