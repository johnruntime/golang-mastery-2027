package main

import (
	"errors"
	"testing"
)

func TestShipping(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		want    int
		wantErr error
	}{
		{"empty order", 0, 499, nil},
		{"just below free", 4999, 499, nil},
		{"free boundary", 5000, 0, nil},
		{"negative", -1, 0, errNegative},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shipping(tt.total)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("shipping(%d) = %d, want %d", tt.total, got, tt.want)
			}
		})
	}
}
