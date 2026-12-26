package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log"
)

const (
	iterations = 600_000 // OWASP's figure for PBKDF2-HMAC-SHA256 when this was written
	keyLen     = 32
)

type Hash struct {
	Salt, Key  []byte
	Iterations int // stored so the cost can be raised later
}

func hashPassword(password string) (Hash, error) {
	salt := make([]byte, 16)
	rand.Read(salt) // never returns an error since Go 1.24
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLen)
	return Hash{salt, key, iterations}, err
}

func (h Hash) Matches(password string) bool {
	key, err := pbkdf2.Key(sha256.New, password, h.Salt, h.Iterations, len(h.Key))
	return err == nil && subtle.ConstantTimeCompare(key, h.Key) == 1
}

func main() {
	first, err := hashPassword("correct horse battery staple")
	if err != nil {
		log.Fatal(err)
	}
	second, err := hashPassword("correct horse battery staple")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("right password:", first.Matches("correct horse battery staple"))
	fmt.Println("wrong password:", first.Matches("Tr0ub4dor&3"))
	fmt.Println("same password, same key:", subtle.ConstantTimeCompare(first.Key, second.Key) == 1)
}
