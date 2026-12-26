package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	stock := map[string]int{"apple": 5, "banana": 0}
	stock["cherry"] += 3

	if qty, ok := stock["banana"]; ok {
		fmt.Println("banana is listed with", qty)
	}
	if _, ok := stock["mango"]; !ok {
		fmt.Println("mango is not listed")
	}

	delete(stock, "banana")
	for _, name := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(name, stock[name])
	}

	seen := map[string]struct{}{}
	for _, w := range strings.Fields("go is fun go") {
		seen[w] = struct{}{}
	}
	fmt.Println("unique words:", len(seen))
}
