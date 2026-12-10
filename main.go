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

func (u *User) Deposit(amount float64) error {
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
		return errors.New("недостаточно средств")
	}
	u.Balance -= amount
	return nil
}

func main() {
	user1 := User{ID: "1", Name: "User1", Balance: 1000}
	user2 := User{ID: "2", Name: "User2", Balance: 500}

	// Пополнения
	user1.Deposit(200)
	fmt.Printf("После пополнения %s: %.2f\n", user1.Name, user1.Balance)

	user2.Deposit(100)
	fmt.Printf("После пополнения %s: %.2f\n", user2.Name, user2.Balance)

	// Снятия
	if err := user1.Withdraw(300); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("После снятия %s: %.2f\n", user1.Name, user1.Balance)

	if err := user2.Withdraw(200); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("После снятия %s: %.2f\n", user2.Name, user2.Balance)

	// Неудачное снятие — баланс не меняется
	if err := user1.Withdraw(5000); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("После неудачного снятия %s: %.2f\n", user1.Name, user1.Balance)
}
