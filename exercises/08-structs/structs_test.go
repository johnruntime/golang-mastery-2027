package structs

import "testing"

func TestLargest(t *testing.T) {
	got := Largest([]Rect{{1, 1}, {3, 3}, {2, 2}})
	if got != (Rect{3, 3}) {
		t.Errorf("got %+v", got)
	}
}
