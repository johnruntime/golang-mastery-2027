package packagesandmodules

import "testing"

func TestIsExported(t *testing.T) {
	for name, want := range map[string]bool{"Clamp": true, "clamp": false, "": false, "Éa": true} {
		if got := IsExported(name); got != want {
			t.Errorf("IsExported(%q) = %v", name, got)
		}
	}
}
