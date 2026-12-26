# 07. Pointers

[Module index](../README.md)

## What You Will Learn

- Take and follow addresses
- Decide when a function needs a pointer
- Handle nil safely

## Why This Concept Matters

Go passes every argument by value. Pointers are how a function changes the caller's data.

## Core Explanation

`&x` is the address of `x` and `*p` is the value at that address. There is no pointer arithmetic in ordinary Go. The compiler decides whether a value lives on the stack or the heap, so returning the address of a local is safe.

## Syntax and Fundamentals

```go
var p *int   // nil
p = &x
*p = 10
u := &User{Name: "Ada"}
u.Name = "Bo" // automatic dereference
```

## Practical Code Examples

The full program is in [`main.go`](main.go). Run it from this folder with `go run .`

<!-- code -->
```go
package main

import "fmt"

type account struct{ balance int }

func depositCopy(a account, amount int) { a.balance += amount }

func deposit(a *account, amount int) { a.balance += amount }

func newAccount() *account {
	a := account{balance: 10}
	return &a // safe: the compiler keeps a alive
}

func main() {
	x := 5
	p := &x
	*p = 8
	fmt.Println("x:", x)

	acc := newAccount()
	depositCopy(*acc, 50)
	fmt.Println("after copy:", acc.balance)
	deposit(acc, 50)
	fmt.Println("after pointer:", acc.balance)

	var missing *account
	fmt.Println("nil pointer:", missing == nil)
}
```
<!-- end -->

## Code Walkthrough

- `depositCopy` changes its own copy only.
- `deposit` changes the original.
- `newAccount` returns a local's address without any problem.

## Expected Output

<!-- output -->
```text
x: 8
after copy: 10
after pointer: 60
nil pointer: true
```
<!-- end -->

## Common Mistakes

- Dereferencing a nil pointer, which panics.
- Using pointers to small values just for speed. Measure first.

## Best Practices

- Use a pointer to mutate, to represent absence, or to avoid copying large or lock-holding structs.

## Real-World Applications

Database handles such as `*sql.DB` are shared through pointers.

## Practice Exercises

1. Write `increment(*int)`.
2. Build a two-node linked list.

**Graded exercise:** complete [the stub](../../exercises/07-pointers/pointers.go), then run `go test ./exercises/07-pointers`. Compare with [the solution](../../solutions/07-pointers/pointers.go) afterwards.

## Challenge Questions

1. Are maps passed by value? Why do changes still show?
2. What does `go build -gcflags=-m` report for `newAccount`?

## Further Reading

- [Go FAQ: pointers](https://go.dev/doc/faq#Pointers)

## What Comes Next

[Structs and Embedding](../08-structs/README.md)
