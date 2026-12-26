package methods

import "testing"

func TestCounter(t *testing.T) {
	var c Counter
	c.Inc()
	c.Inc()
	if c.Value() != 2 {
		t.Errorf("got %d", c.Value())
	}
}
