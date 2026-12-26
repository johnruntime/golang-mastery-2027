package authz

import "testing"

func TestCanDelete(t *testing.T) {
	for _, tt := range []struct {
		id, role, owner string
		want            bool
	}{
		{"a", "member", "a", true},
		{"b", "member", "a", false},
		{"c", "admin", "a", true},
		{"", "admin", "a", false},
		{"", "member", "", false},
	} {
		if got := CanDelete(tt.id, tt.role, tt.owner); got != tt.want {
			t.Errorf("CanDelete(%q, %q, %q) = %v", tt.id, tt.role, tt.owner, got)
		}
	}
}
