package main

import (
	"fmt"
	"testing"
)

type point struct{ x, y int }

var sink *point

//go:noinline
func byValue() point { return point{1, 2} }

//go:noinline
func byPointer() *point { return &point{1, 2} }

func main() {
	var total int
	v := testing.AllocsPerRun(100, func() { total += byValue().x })
	p := testing.AllocsPerRun(100, func() { sink = byPointer() })

	fmt.Println("heap allocations by value:", v)
	fmt.Println("heap allocations by pointer:", p)
}
