package maps

import "strings"

// WordCount counts words, ignoring case.
func WordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(strings.ToLower(s)) {
		counts[w]++
	}
	return counts
}
