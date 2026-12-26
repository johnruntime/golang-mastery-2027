package escape

type Vec struct{ X, Y float64 }

// Add returns a+b without any heap allocation.
func Add(a, b *Vec) Vec {
	return Vec{a.X + b.X, a.Y + b.Y}
}
