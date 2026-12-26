package unit

import "testing"

func TestDiscount(t *testing.T) {
	for _, tt := range []struct{ items, want int }{{0, 0}, {9, 0}, {10, 5}, {49, 5}, {50, 10}} {
		if got := Discount(tt.items); got != tt.want {
			t.Errorf("Discount(%d) = %d, want %d", tt.items, got, tt.want)
		}
	}
}
