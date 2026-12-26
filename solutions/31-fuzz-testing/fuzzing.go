package fuzzing

import "slices"

// Reverse reverses a string by runes.
// Invalid UTF-8 is outside its contract.
func Reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}
