package mocking

import "time"

// Greeting returns "Good morning" before noon and "Good afternoon" otherwise,
// using now() to read the time.
func Greeting(now func() time.Time) string {
	if now().Hour() < 12 {
		return "Good morning"
	}
	return "Good afternoon"
}
