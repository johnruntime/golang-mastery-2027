package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type once struct {
	mu      sync.Mutex
	balance int
}

// withdraw checks and updates under one lock.
func (o *once) withdraw(amount int) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.balance < amount {
		return false
	}
	o.balance -= amount
	return true
}

func main() {
	var hits atomic.Int64
	var succeeded atomic.Int64
	account := &once{balance: 100}
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			hits.Add(1)
			if account.withdraw(10) {
				succeeded.Add(1)
			}
		})
	}
	wg.Wait()

	fmt.Println("hits:", hits.Load())
	fmt.Println("withdrawals:", succeeded.Load(), "balance:", account.balance)
}
