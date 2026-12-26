package arraysandslices

import "slices"

// Reverse returns a reversed copy and leaves s unchanged.
func Reverse(s []int) []int {
	out := slices.Clone(s)
	slices.Reverse(out)
	return out
}
