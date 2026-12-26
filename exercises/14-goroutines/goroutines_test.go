package goroutines

import (
	"slices"
	"testing"
)

func TestLengths(t *testing.T) {
	if got := Lengths([]string{"go", "", "gopher"}); !slices.Equal(got, []int{2, 0, 6}) {
		t.Errorf("got %v", got)
	}
}
