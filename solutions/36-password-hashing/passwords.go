package passwords

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
)

// Verify reports whether password matches a PBKDF2-HMAC-SHA256 key.
func Verify(password string, salt, key []byte, iterations int) bool {
	if len(key) == 0 || iterations < 1 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(key))
	return err == nil && subtle.ConstantTimeCompare(got, key) == 1
}
