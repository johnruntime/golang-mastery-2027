package main

import (
	"slices"
	"testing"
)

var words = slices.Repeat([]string{"go"}, 1000)

var sink string

func TestJoin(t *testing.T) {
	if joinPlus(words) != joinBuilder(words) {
		t.Error("results differ")
	}
}

func BenchmarkPlus(b *testing.B) {
	for b.Loop() {
		sink = joinPlus(words)
	}
}

func BenchmarkBuilder(b *testing.B) {
	for b.Loop() {
		sink = joinBuilder(words)
	}
}
