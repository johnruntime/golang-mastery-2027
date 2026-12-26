package main

import (
	"fmt"
	"strings"
)

func joinPlus(words []string) string {
	s := ""
	for _, w := range words {
		s += w
	}
	return s
}

func joinBuilder(words []string) string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
	}
	return b.String()
}

func main() {
	words := []string{"pro", "file", " ", "first"}
	fmt.Println(joinPlus(words))
	fmt.Println(joinPlus(words) == joinBuilder(words))
}
