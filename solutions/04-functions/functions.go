package functions

import "slices"

// MinMax returns the smallest and largest value. ok is false for no input.
func MinMax(nums ...int) (lo, hi int, ok bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	return slices.Min(nums), slices.Max(nums), true
}
