package fanin

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	a, b := make(chan string, 1), make(chan string, 1)
	a <- "a"
	b <- "b"
	close(a)
	close(b)
	var got []string
	for v := range Merge(a, b) {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("got %v", got)
	}
}
