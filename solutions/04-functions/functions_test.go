package functions

import "testing"

func TestMinMax(t *testing.T) {
	if lo, hi, ok := MinMax(3, -1, 7); lo != -1 || hi != 7 || !ok {
		t.Errorf("got %d %d %v", lo, hi, ok)
	}
	if _, _, ok := MinMax(); ok {
		t.Error("empty input should not be ok")
	}
}
