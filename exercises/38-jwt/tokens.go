package tokens

// Verify checks a "value.signature" string, where signature is the unpadded
// URL-safe base64 of HMAC-SHA256(value, key). It returns the value if genuine.
func Verify(signed string, key []byte) (string, bool) {
	return "", false // TODO
}
