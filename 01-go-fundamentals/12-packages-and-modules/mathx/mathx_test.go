package mathx

import "testing"

func TestClamp(t *testing.T) {
	tests := []struct{ v, want int }{{-1, 0}, {5, 5}, {11, 10}}
	for _, tt := range tests {
		if got := Clamp(tt.v, 0, 10); got != tt.want {
			t.Errorf("Clamp(%d) = %d, want %d", tt.v, got, tt.want)
		}
	}
}
