package main

import "fmt"

type Audit struct {
	CreatedBy string
}

func (a Audit) Describe() string { return "created by " + a.CreatedBy }

type Product struct {
	Audit // embedded
	Name  string
	Price int // cents
}

func NewProduct(name string, price int) Product {
	return Product{Audit: Audit{CreatedBy: "system"}, Name: name, Price: price}
}

func main() {
	p := NewProduct("Keyboard", 4500)
	q := p // copies all fields
	q.Price = 3000

	fmt.Printf("%s: %d vs %d\n", p.Name, p.Price, q.Price)
	fmt.Println(p.CreatedBy, "|", p.Describe())
	fmt.Println("equal:", p == q)
	fmt.Printf("%+v\n", p)
}
