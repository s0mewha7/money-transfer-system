package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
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

// ProcessingTransaction обрабатывает одну транзакцию.
func (p *PaymentSystem) ProcessingTransaction(tx Transaction) error {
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

func (u *User) Deposit(amount float64) errors {
	if amount <= 0 {
		return errors.New("amount <= 0!")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float64) error {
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
	ps.AddUser("1")
	ps.Users["1"].Deposit(1000)
	fmt.Printf("Баланс UserID 1: %.2f\n", ps.Users["1"].Balance)

	fmt.Println("Создаю UserID: 2 с балансом 500")
	ps.AddUser("2")
	ps.Users["2"].Deposit(500)
	fmt.Printf("Баланс UserID 2: %.2f\n", ps.Users["2"].Balance)

	fmt.Println("Перевожу с UserID: 1 на UserID: 2 сумму в размере 200")
	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})

	fmt.Println("Перевожу с UserID: 2 на UserID: 1 сумму в размере 50")
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})

	// Обрабатываем очередь по одной транзакции; ошибка не прерывает остальные.
	for _, tx := range ps.TransactionQueue {
		if err := ps.ProcessingTransaction(tx); err != nil {
			fmt.Printf("Ошибка транзакции %s -> %s: %v\n", tx.FromID, tx.ToID, err)
		} else {
			fmt.Printf("Успешно: %s -> %s %.2f\n", tx.FromID, tx.ToID, tx.Amount)
		}
		fmt.Printf("Баланс UserID %s: %.2f\n", tx.FromID, ps.Users[tx.FromID].Balance)
		fmt.Printf("Баланс UserID %s: %.2f\n", tx.ToID, ps.Users[tx.ToID].Balance)
	}

	fmt.Println("Итого")
	fmt.Printf("User 1: %.2f (ожидалось 850)\n", ps.Users["1"].Balance)
	fmt.Printf("User 2: %.2f (ожидалось 650)\n", ps.Users["2"].Balance)
}
