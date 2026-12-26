package tokens

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestVerify(t *testing.T) {
	key := []byte("test-key")
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("ada"))
	good := "ada." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if v, ok := Verify(good, key); !ok || v != "ada" {
		t.Fatalf("got %q %v", v, ok)
	}
	for _, bad := range []string{"", "ada", "ada.", "bob" + good[3:], good + "x"} {
		if _, ok := Verify(bad, key); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, ok := Verify(good, []byte("other")); ok {
		t.Error("accepted wrong key")
	}
}
