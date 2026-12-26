package fuzzing

// Reverse reverses a string by runes. This version breaks non-ASCII text.
// Invalid UTF-8 is outside its contract.
func Reverse(s string) string {
	b := []byte(s) // TODO
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
