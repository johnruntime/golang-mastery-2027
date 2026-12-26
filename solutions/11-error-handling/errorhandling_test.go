package errorhandling

import "testing"

func TestParsePort(t *testing.T) {
	if n, err := ParsePort("8080"); n != 8080 || err != nil {
		t.Errorf("got %d, %v", n, err)
	}
	for _, bad := range []string{"0", "70000", "abc", ""} {
		if _, err := ParsePort(bad); err == nil {
			t.Errorf("ParsePort(%q) should fail", bad)
		}
	}
}
