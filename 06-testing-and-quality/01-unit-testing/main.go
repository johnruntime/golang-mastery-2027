package main

import (
	"errors"
	"fmt"
)

var errNegative = errors.New("negative amount")

// shipping returns the fee in cents for an order total in cents.
func shipping(total int) (int, error) {
	switch {
	case total < 0:
		return 0, errNegative
	case total >= 5000:
		return 0, nil
	default:
		return 499, nil
	}
}

func main() {
	fmt.Println(shipping(1000))
	fmt.Println(shipping(5000))
	fmt.Println(shipping(-1))
}
