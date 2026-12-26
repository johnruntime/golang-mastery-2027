package fuzzing

import (
	"testing"
	"unicode/utf8"
)

func FuzzReverse(f *testing.F) {
	for _, s := range []string{"", "go", "héllo", "日本"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip()
		}
		got := Reverse(s)
		if !utf8.ValidString(got) {
			t.Errorf("Reverse(%q) = %q is not valid UTF-8", s, got)
		}
		if Reverse(got) != s {
			t.Errorf("reversing %q twice changed it", s)
		}
	})
}
