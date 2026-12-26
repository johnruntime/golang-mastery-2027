package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func find(raw string) (string, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return "", &ValidationError{Field: "id"}
	}
	if id != 1 {
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	return "Ada", nil
}

func main() {
	for _, raw := range []string{"1", "2", "x"} {
		name, err := find(raw)
		var invalid *ValidationError
		switch {
		case errors.Is(err, ErrNotFound):
			fmt.Println("404:", err)
		case errors.As(err, &invalid):
			fmt.Println("400: bad field", invalid.Field)
		case err != nil:
			fmt.Println("500:", err)
		default:
			fmt.Println("200:", name)
		}
	}
}
