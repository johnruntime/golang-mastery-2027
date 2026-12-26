package main

import (
	"fmt"
	"strings"
)

// parsePair splits "key=value" at the first "=".
func parsePair(s string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(s, "=")
	if !ok || key == "" {
		return "", "", false
	}
	return key, value, true
}

func main() {
	for _, s := range []string{"a=1", "a=b=c", "=x", "plain"} {
		k, v, ok := parsePair(s)
		fmt.Printf("%q -> %q %q %v\n", s, k, v, ok)
	}
}
