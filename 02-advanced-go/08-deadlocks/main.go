package main

import (
	"fmt"
	"sync"
)

type account struct {
	id      int
	mu      sync.Mutex
	balance int
}

// transfer always locks the lower id first, so two transfers cannot wait on each other.
func transfer(from, to *account, amount int) {
	first, second := from, to
	if to.id < from.id {
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	from.balance -= amount
	to.balance += amount
}

func main() {
	a := &account{id: 1, balance: 500}
	b := &account{id: 2, balance: 500}

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { transfer(a, b, 2) })
		wg.Go(func() { transfer(b, a, 1) })
	}
	wg.Wait()

	fmt.Println(a.balance, b.balance)
}
