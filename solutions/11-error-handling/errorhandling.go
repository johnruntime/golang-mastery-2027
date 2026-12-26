package errorhandling

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrEmpty = errors.New("empty input")

// ParsePort returns a port from 1 to 65535. Empty input wraps ErrEmpty.
func ParsePort(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("parse port: %w", ErrEmpty)
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port: %w", err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("parse port: %d out of range", n)
	}
	return n, nil
}
