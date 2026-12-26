package escape

import "testing"

var sink float64

func TestAdd(t *testing.T) {
	a, b := Vec{1, 2}, Vec{3, 4}
	if got := Add(&a, &b); got != (Vec{4, 6}) {
		t.Fatalf("got %+v", got)
	}
	if n := testing.AllocsPerRun(100, func() { sink = Add(&a, &b).X }); n != 0 {
		t.Errorf("%v allocations, want 0", n)
	}
}
