package main

import (
	"context"
	"errors"
	"testing"
)

type fakeMailer struct {
	sent []string
	err  error
}

func (f *fakeMailer) Send(_ context.Context, to, _ string) error {
	f.sent = append(f.sent, to)
	return f.err
}

func TestRegister(t *testing.T) {
	fake := &fakeMailer{}
	if err := register(t.Context(), fake, "a@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(fake.sent) != 1 || fake.sent[0] != "a@example.com" {
		t.Errorf("sent = %v", fake.sent)
	}

	down := errors.New("smtp down")
	if err := register(t.Context(), &fakeMailer{err: down}, "a@example.com"); !errors.Is(err, down) {
		t.Errorf("err = %v", err)
	}
}
