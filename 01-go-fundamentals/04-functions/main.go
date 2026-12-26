package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func sum(nums ...int) (total int) {
	for _, n := range nums {
		total += n
	}
	return total
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	if q, err := divide(10, 4); err == nil {
		fmt.Println("quotient:", q)
	}
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("sum:", sum(1, 2, 3), sum([]int{4, 5}...))

	next := counter()
	next()
	fmt.Println("counter:", next())

	defer fmt.Println("deferred first, runs last")
	defer fmt.Println("deferred second, runs first")
	fmt.Println("end of main")
}
