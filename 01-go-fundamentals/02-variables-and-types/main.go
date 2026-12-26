package main

import (
	"fmt"
	"strconv"
)

const taxRate = 0.17

func main() {
	var quantity int = 3
	price := 49.5
	var note string // zero value: ""

	subtotal := float64(quantity) * price
	total := subtotal * (1 + taxRate)
	fmt.Printf("subtotal=%.2f total=%.2f note=%q\n", subtotal, total, note)

	fmt.Println("7/2 =", 7/2, "remainder", 7%2, "float:", 7.0/2)

	var small uint8 = 255
	small++
	fmt.Println("uint8 255+1 =", small)

	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	word := "héllo"
	fmt.Println("bytes:", len(word), "runes:", len([]rune(word)))
}
