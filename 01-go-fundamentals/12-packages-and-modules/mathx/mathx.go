// Package mathx holds small numeric helpers.
package mathx

// Clamp limits v to the range [lo, hi].
func Clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
