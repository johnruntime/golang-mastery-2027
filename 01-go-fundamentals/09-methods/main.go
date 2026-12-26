package main

import (
	"fmt"
	"strings"
)

type Stack struct{ items []string }

func (s *Stack) Push(v string) { s.items = append(s.items, v) }

func (s *Stack) Pop() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}

func (s Stack) String() string { return "[" + strings.Join(s.items, " ") + "]" }

func main() {
	var s Stack // zero value is ready to use
	s.Push("a")
	s.Push("b")
	fmt.Println(s)

	v, ok := s.Pop()
	fmt.Println(v, ok, s)
}
