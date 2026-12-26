package main

import "fmt"

func grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 75:
		return "B"
	case score >= 60:
		return "C"
	default:
		return "F"
	}
}

func main() {
	for i := 1; i <= 3; i++ {
		fmt.Println("attempt", i)
	}

	for i, s := range []int{95, 80, 41} {
		if g := grade(s); g == "F" {
			fmt.Printf("student %d: retake\n", i)
		} else {
			fmt.Printf("student %d: %s\n", i, g)
		}
	}

	n := 1
	for n < 100 {
		n *= 3
	}
	fmt.Println("first power of 3 >= 100:", n)

	for i := range 6 {
		if i%2 == 0 {
			continue
		}
		if i > 3 {
			break
		}
		fmt.Println("odd:", i)
	}
}
