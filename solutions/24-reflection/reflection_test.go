package reflection

import (
	"slices"
	"testing"
)

func TestFieldNames(t *testing.T) {
	v := struct {
		A, B   int
		hidden int
	}{}
	if got := FieldNames(v); !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("got %v", got)
	}
	if FieldNames(1) != nil || FieldNames(nil) != nil {
		t.Error("non-structs should give nil")
	}
}
