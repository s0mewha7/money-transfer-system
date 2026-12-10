package main

import (
	"errors"
	"fmt"
	"sync"
)

type User struct {
	ID      string
	Name    string
	Balance float64
	mu      sync.Mutex
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func NewPaymentSystem() *PaymentSystem {
	return &PaymentSystem{
		Users:            make(map[string]*User),
		TransactionQueue: []Transaction{},
	}
}

func (p *PaymentSystem) AddUser(ID string) {
	p.Users[ID] = &User{ID: ID}
}

func (p *PaymentSystem) AddTransaction(tx Transaction) {
	p.TransactionQueue = append(p.TransactionQueue, tx)
}

func (ps *PaymentSystem) Worker(wg *sync.WaitGroup, ch <-chan Transaction) {
	defer wg.Done()
	for transaction := range ch {
		if err := ps.ProcessingTransactions(transaction); err != nil {
			fmt.Printf("worker: failed to process transaction from %q to %q (amount %.2f): %v\n",
				transaction.FromID, transaction.ToID, transaction.Amount, err)
		}
	}
}

func (p *PaymentSystem) ProcessingTransactions(tx Transaction) error {
	to, ok := p.Users[tx.ToID]
	if !ok {
		return fmt.Errorf("recipient %q not found", tx.ToID)
	}

	from, ok := p.Users[tx.FromID]
	if !ok {
		return fmt.Errorf("sender %q not found", tx.FromID)
	}

	if err := from.Withdraw(tx.Amount); err != nil {
		return err
	}

	to.Deposit(tx.Amount)
	return nil
}

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if amount <= 0 {
		return errors.New("amount <= 0!")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if amount <= 0 {
		return errors.New("amount <= 0!")
	}

	if u.Balance < amount {
		return fmt.Errorf("insufficient funds: balance %.2f, requested %.2f", u.Balance, amount)
	}

	u.Balance -= amount
	return nil
}

func main() {
	ps := NewPaymentSystem()

	fmt.Println("Создаю UserID: 1 с балансом 1000")
	fmt.Println("Создаю UserID: 2 с балансом 500")

	ps.AddUser("1")
	ps.Users["1"].Deposit(1000)
	ps.AddUser("2")
	ps.Users["2"].Deposit(500)

	fmt.Println("Перевожу с UserID: 1 на UserID: 2 сумму в размере 200")
	fmt.Println("Перевожу с UserID: 2 на UserID: 1 сумму в размере 50")

	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})

	ch := make(chan Transaction, len(ps.TransactionQueue))

	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go ps.Worker(&wg, ch)
	}

	for _, tx := range ps.TransactionQueue {
		ch <- tx
	}
	close(ch)

	wg.Wait()

	fmt.Println("Итого")
	fmt.Printf("У первого пользователя должно получиться 850, а получилось %f\n", ps.Users["1"].Balance)
	fmt.Printf("У второго пользователя должно получиться 650, а получилось %f\n", ps.Users["2"].Balance)
}
