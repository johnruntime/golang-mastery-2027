package validation

import (
	"strings"
	"testing"
)

func TestValidUsername(t *testing.T) {
	for in, want := range map[string]bool{
		"ada": true, "go_dev_1": true, "ab": false, "Ada": false,
		"a b c": false, "héllo": false, strings.Repeat("a", 21): false,
	} {
		if got := ValidUsername(in); got != want {
			t.Errorf("ValidUsername(%q) = %v", in, got)
		}
	}
}
