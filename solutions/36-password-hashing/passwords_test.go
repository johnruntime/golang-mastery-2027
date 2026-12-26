package passwords

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"testing"
)

func TestVerify(t *testing.T) {
	salt := []byte("0123456789abcdef")
	key, err := pbkdf2.Key(sha256.New, "secret", salt, 1000, 32) // low cost only for the test
	if err != nil {
		t.Fatal(err)
	}
	if !Verify("secret", salt, key, 1000) {
		t.Error("correct password rejected")
	}
	if Verify("Secret", salt, key, 1000) {
		t.Error("wrong password accepted")
	}
	if Verify("secret", salt, nil, 1000) {
		t.Error("empty key accepted")
	}
}
