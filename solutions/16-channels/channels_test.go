package channels

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	var got []int
	for v := range Squares([]int{2, 3}) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{4, 9}) {
		t.Errorf("got %v", got)
	}
}
