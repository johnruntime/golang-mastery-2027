package errorhandling

import "errors"

var ErrEmpty = errors.New("empty input")

// ParsePort returns a port from 1 to 65535. Empty input wraps ErrEmpty.
func ParsePort(s string) (int, error) {
	return 0, nil // TODO
}
