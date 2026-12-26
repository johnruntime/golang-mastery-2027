package interfaces

import "testing"

type fake struct{ err bool }

type failure struct{}

func (failure) Error() string { return "failed" }

func (f fake) Notify(string) error {
	if f.err {
		return failure{}
	}
	return nil
}

func TestBroadcast(t *testing.T) {
	if got := Broadcast("hi", fake{}, fake{err: true}, fake{}); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}
