package main

import (
	"context"
	"errors"
	"fmt"
)

type ctxKey struct{} // private type: no other package can collide with it

var errShuttingDown = errors.New("shutting down")

func handle(ctx context.Context) error {
	id, _ := ctx.Value(ctxKey{}).(string)
	<-ctx.Done() // stands in for slow work that respects cancellation
	return fmt.Errorf("request %s: %w", id, ctx.Err())
}

func main() {
	root, cancelRoot := context.WithCancelCause(context.Background())
	ctx := context.WithValue(root, ctxKey{}, "r-1")

	done := make(chan error)
	go func() { done <- handle(ctx) }()

	cancelRoot(errShuttingDown)
	err := <-done

	fmt.Println(err)
	fmt.Println("is canceled:", errors.Is(err, context.Canceled))
	fmt.Println("cause:", context.Cause(ctx))

	detached := context.WithoutCancel(ctx)
	fmt.Println("detached error:", detached.Err())
}
