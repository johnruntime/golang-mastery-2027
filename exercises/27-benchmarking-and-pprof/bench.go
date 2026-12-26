package bench

// Repeat returns s written n times. Do not use strings.Repeat.
func Repeat(s string, n int) string {
	out := ""
	for range n {
		out += s // TODO: make this allocate once
	}
	return out
}
