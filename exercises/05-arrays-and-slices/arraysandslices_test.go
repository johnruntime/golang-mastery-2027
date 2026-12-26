package arraysandslices

import "testing"

func TestReverse(t *testing.T) {
	in := []int{1, 2, 3}
	got := Reverse(in)
	if len(got) != 3 || got[0] != 3 || got[2] != 1 {
		t.Errorf("got %v", got)
	}
	if in[0] != 1 {
		t.Error("input was modified")
	}
}
