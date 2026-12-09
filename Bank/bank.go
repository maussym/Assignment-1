package bank

import (
	"errors"
	"math"
)

type BankAccount struct {
	transactions []int64
}

func (a *BankAccount) Deposit(amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if amount > math.MaxInt64-a.GetBalance() {
		return errors.New("deposit would exceed the balance limit")
	}
	a.transactions = append(a.transactions, amount)
	return nil
}

func (a *BankAccount) Withdraw(amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if amount > a.GetBalance() {
		return errors.New("insufficient funds")
	}
	a.transactions = append(a.transactions, -amount)
	return nil
}

func (a *BankAccount) GetBalance() int64 {
	var balance int64
	for _, amount := range a.transactions {
		balance += amount
	}
	return balance
}
