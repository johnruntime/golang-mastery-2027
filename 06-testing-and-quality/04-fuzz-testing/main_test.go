package main

import "testing"

func FuzzParsePair(f *testing.F) {
	f.Add("a=1")
	f.Add("=")
	f.Fuzz(func(t *testing.T, s string) {
		k, v, ok := parsePair(s)
		if ok && k+"="+v != s {
			t.Errorf("parsePair(%q) = %q, %q", s, k, v)
		}
	})
}
