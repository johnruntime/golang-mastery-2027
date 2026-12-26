package bench

import "strings"

// Repeat returns s written n times. Do not use strings.Repeat.
func Repeat(s string, n int) string {
	var b strings.Builder
	b.Grow(len(s) * n)
	for range n {
		b.WriteString(s)
	}
	return b.String()
}
