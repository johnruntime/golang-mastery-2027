package integration

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	got, err := SaveLoad(path, "hello")
	if got != "hello" || err != nil {
		t.Fatalf("got %q, %v", got, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "hello" {
		t.Errorf("file holds %q, %v", data, err)
	}
	if _, err := SaveLoad(filepath.Join(path, "nope"), "x"); err == nil {
		t.Error("expected an error")
	}
}
