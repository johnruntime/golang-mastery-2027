package main

import (
	"fmt"

	"github.com/johnruntime/golang-mastery-2027/01-go-fundamentals/12-packages-and-modules/mathx"
)

func main() {
	fmt.Println("clamp:", mathx.Clamp(15, 0, 10))
	fmt.Println("clamp:", mathx.Clamp(-3, 0, 10))
}
