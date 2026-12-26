package restapi

import (
	"math"
	"slices"
	"testing"
)

func TestPage(t *testing.T) {
	items := []string{"a", "b", "c"}
	if got := Page(items, 1, 2); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("page 1 = %v", got)
	}
	if got := Page(items, 2, 2); !slices.Equal(got, []string{"c"}) {
		t.Errorf("page 2 = %v", got)
	}
	for _, p := range []int{0, 3, math.MaxInt} {
		if got := Page(items, p, 2); got != nil {
			t.Errorf("page %d = %v, want nil", p, got)
		}
	}
}
