package main

import (
	"context"
	"fmt"
)

// Mailer is declared here, by the code that uses it.
type Mailer interface {
	Send(ctx context.Context, to, subject string) error
}

func register(ctx context.Context, m Mailer, email string) error {
	if email == "" {
		return fmt.Errorf("register: email required")
	}
	if err := m.Send(ctx, email, "Welcome"); err != nil {
		return fmt.Errorf("register: %w", err)
	}
	return nil
}

type consoleMailer struct{}

func (consoleMailer) Send(_ context.Context, to, subject string) error {
	fmt.Println("send:", to, subject)
	return nil
}

func main() {
	fmt.Println(register(context.Background(), consoleMailer{}, "ada@example.com"))
}
