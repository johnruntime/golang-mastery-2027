# 08. Structs and Embedding

[Module index](../README.md)

## What You Will Learn

- Define and copy structs
- Write constructor functions
- Compose types by embedding

## Why This Concept Matters

Structs model your domain.

## Core Explanation

A struct groups named fields. Names starting with a capital letter are visible outside the package. **Embedding** promotes the inner type's fields and methods to the outer type. It is composition, not inheritance: a `Product` is not an `Audit`.

## Syntax and Fundamentals

```go
type User struct {
	ID   int
	Name string `json:"name"`
}
u := User{ID: 1, Name: "Ada"}
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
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
```
<!-- end -->

## Code Walkthrough

- `q := p` makes a separate copy.
- `p.CreatedBy` and `p.Describe()` are promoted from `Audit`.
- Structs with only comparable fields support `==`.

## Expected Output

<!-- output -->
```text
Keyboard: 4500 vs 3000
system | created by system
equal: false
{Audit:{CreatedBy:system} Name:Keyboard Price:4500}
```
<!-- end -->

## Common Mistakes

- Positional literals, which break when fields are added.
- Assuming a struct copy also copies the data behind its slices and maps.

## Best Practices

- Make the zero value useful where possible.
- Add a constructor only when there are rules to enforce.

## Real-World Applications

Request bodies, database rows and configuration are structs.

## Practice Exercises

1. Model a library book and a loan.
2. Embed a `Timestamps` struct in both.

**Graded exercise:** complete [the stub](../../exercises/08-structs/structs.go), then run `go test ./exercises/08-structs`. Compare with [the solution](../../solutions/08-structs/structs.go) afterwards.

## Challenge Questions

1. What happens if two embedded types have the same field name?
2. How does field order affect struct size?

## Further Reading

- [Effective Go: embedding](https://go.dev/doc/effective_go#embedding)

## What Comes Next

[Methods and Receivers](../09-methods/README.md)
