package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(accountNumber, holderName string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       balance,
		Transactions:  make([]string, 0),
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Withdrawal: %.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
