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
