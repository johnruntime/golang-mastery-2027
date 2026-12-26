package main

import (
	"fmt"
	"slices"
)

func main() {
	arr := [3]int{1, 2, 3}
	copyOfArr := arr
	copyOfArr[0] = 99
	fmt.Println("arrays copy:", arr, copyOfArr)

	base := []int{10, 20, 30, 40}
	view := base[1:3]
	fmt.Println("view:", view, "len:", len(view), "cap:", cap(view))

	view = append(view, 999) // still inside capacity
	fmt.Println("base changed:", base)

	safe := base[1:3:3] // capacity limited to 2
	safe = append(safe, 7)
	safe[0] = -1
	fmt.Println("base unchanged:", base, "safe:", safe)

	clone := slices.Clone(base)
	slices.Sort(clone)
	fmt.Println("sorted clone:", clone, "contains 40:", slices.Contains(clone, 40))
}
