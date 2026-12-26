package bench

import "testing"

var sink string

func TestRepeat(t *testing.T) {
	if got := Repeat("ab", 3); got != "ababab" {
		t.Fatalf("got %q", got)
	}
	if n := testing.AllocsPerRun(100, func() { sink = Repeat("ab", 1000) }); n > 1 {
		t.Errorf("%v allocations, want 1", n)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		sink = Repeat("ab", 1000)
	}
}
