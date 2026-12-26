package memory

import "testing"

var sink []int

func TestSquares(t *testing.T) {
	if got := Squares(4); len(got) != 4 || got[3] != 9 {
		t.Fatalf("got %v", got)
	}
	if n := testing.AllocsPerRun(100, func() { sink = Squares(10_000) }); n > 1 {
		t.Errorf("%v allocations, want 1", n)
	}
}
