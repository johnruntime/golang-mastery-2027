package unit

// Discount returns the percentage off: 0 below 10 items, 5 from 10, 10 from 50.
func Discount(items int) int {
	switch {
	case items >= 50:
		return 10
	case items >= 10:
		return 5
	}
	return 0
}
