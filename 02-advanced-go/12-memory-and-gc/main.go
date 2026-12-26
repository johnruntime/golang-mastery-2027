package main

import (
	"fmt"
	"runtime"
	"testing"
)

var sink []int // keeps results alive so the compiler cannot discard them

func grow(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	return s
}

func prealloc(n int) []int {
	s := make([]int, 0, n)
	for i := range n {
		s = append(s, i)
	}
	return s
}

func main() {
	a := testing.AllocsPerRun(100, func() { sink = grow(10_000) })
	b := testing.AllocsPerRun(100, func() { sink = prealloc(10_000) })
	fmt.Println("preallocated allocations:", b)
	fmt.Println("growing allocates more:", a > b)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.GC()
	runtime.ReadMemStats(&after)
	fmt.Println("GC cycles advanced:", after.NumGC > before.NumGC)
}
