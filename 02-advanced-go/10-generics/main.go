package main

import (
	"cmp"
	"fmt"
	"strconv"
)

type Number interface {
	~int | ~float64
}

func Sum[T Number](values []T) (total T) {
	for _, v := range values {
		total += v
	}
	return total
}

func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

type Cents int

func main() {
	fmt.Println(Sum([]float64{1.5, 2}))
	fmt.Println(Sum([]Cents{100, 250}))
	fmt.Printf("%q\n", Map([]int{1, 2}, strconv.Itoa))
	fmt.Println(Max("go", "c"))

	s := Set[string]{}
	s.Add("a")
	fmt.Println(s.Has("a"), s.Has("b"))
}
