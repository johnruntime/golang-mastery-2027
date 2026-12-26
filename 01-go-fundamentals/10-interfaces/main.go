package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }
type Square struct{ Side float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }
func (s Square) Area() float64 { return s.Side * s.Side }

func total(shapes []Shape) (sum float64) {
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func describe(v any) string {
	switch x := v.(type) {
	case Circle:
		return fmt.Sprintf("circle r=%.0f", x.R)
	case Shape:
		return "some shape"
	default:
		return fmt.Sprintf("not a shape: %T", x)
	}
}

func main() {
	shapes := []Shape{Circle{R: 1}, Square{Side: 2}}
	fmt.Printf("total area: %.2f\n", total(shapes))
	for _, s := range shapes {
		fmt.Println(describe(s))
	}
	fmt.Println(describe(42))
}
