package filesjsonandstdlib

import "testing"

func TestTotalQty(t *testing.T) {
	n, err := TotalQty([]byte(`[{"name":"a","qty":2},{"name":"b","qty":3}]`))
	if n != 5 || err != nil {
		t.Errorf("got %d, %v", n, err)
	}
	if _, err := TotalQty([]byte(`{`)); err == nil {
		t.Error("bad JSON should fail")
	}
}
