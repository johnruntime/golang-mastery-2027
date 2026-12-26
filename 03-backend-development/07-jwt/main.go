package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	Subject  string `json:"sub"`
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Expires  int64  `json:"exp"`
}

var (
	enc        = base64.RawURLEncoding
	header     = enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	errInvalid = errors.New("invalid token")
)

func signature(data string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return enc.EncodeToString(mac.Sum(nil))
}

func sign(c Claims, key []byte) (string, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	data := header + "." + enc.EncodeToString(payload)
	return data + "." + signature(data, key), nil
}

// verify accepts only the exact header this program issues, which is stricter
// than the JWT standard requires.
func verify(token string, key []byte, now time.Time) (Claims, error) {
	var c Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != header {
		return c, errInvalid
	}
	if !hmac.Equal([]byte(parts[2]), []byte(signature(parts[0]+"."+parts[1], key))) {
		return c, errInvalid
	}
	payload, err := enc.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &c) != nil {
		return Claims{}, errInvalid
	}
	if c.Issuer != "course" || c.Audience != "api" || now.Unix() >= c.Expires {
		return Claims{}, errInvalid
	}
	return c, nil
}

func main() {
	key := []byte("demo-only-key-use-32-random-bytes")
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	token, err := sign(Claims{"ada", "course", "api", now.Add(15 * time.Minute).Unix()}, key)
	if err != nil {
		fmt.Println(err)
		return
	}

	c, err := verify(token, key, now)
	fmt.Println("valid:", c.Subject, err)

	_, err = verify(token, key, now.Add(time.Hour))
	fmt.Println("expired:", err)

	_, err = verify(token+"x", key, now)
	fmt.Println("tampered:", err)

	none := enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + strings.Split(token, ".")[1] + "."
	_, err = verify(none, key, now)
	fmt.Println("alg none:", err)
}
