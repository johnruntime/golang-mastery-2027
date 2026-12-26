package passwords

// Verify reports whether password matches a PBKDF2-HMAC-SHA256 key.
func Verify(password string, salt, key []byte, iterations int) bool {
	return false // TODO
}
