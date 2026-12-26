package generics

import (
	"slices"
	"testing"
)

func TestFilter(t *testing.T) {
	nums := Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(nums, []int{2, 4}) {
		t.Errorf("got %v", nums)
	}
	words := Filter([]string{"", "go"}, func(s string) bool { return s != "" })
	if !slices.Equal(words, []string{"go"}) {
		t.Errorf("got %v", words)
	}
}
