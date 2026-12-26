package maps

import "testing"

func TestWordCount(t *testing.T) {
	got := WordCount("Go go GOPHER")
	if len(got) != 2 || got["go"] != 2 || got["gopher"] != 1 {
		t.Errorf("got %v", got)
	}
}
