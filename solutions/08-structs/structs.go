package structs

type Rect struct{ W, H float64 }

// Largest returns the rectangle with the greatest area.
func Largest(rs []Rect) Rect {
	var best Rect
	for _, r := range rs {
		if r.W*r.H > best.W*best.H {
			best = r
		}
	}
	return best
}
