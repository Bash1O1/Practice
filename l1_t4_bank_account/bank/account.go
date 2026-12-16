package bank

import (
	"errors"
	"fmt"
)

var ErrInsufficientBalance = errors.New("insuffiecient funds")
var ErrInvalidAmount = errors.New("invalid ammount")
var ErrInvalidAccount = errors.New("account do not exist")
var ErrInvalidName = errors.New("account name cannot be empty")
var ErrTransferWithinSameAccounts = errors.New("cannot transfer within same account")

type Paise int

type Account struct {
	name    string
	balance Paise
}

const Rupee = '\u20B9'

func NewAccount(name string, balance Paise) (*Account, error) {
	if name == "" {
		return nil, fmt.Errorf("account cannot be created: %w", ErrInvalidName)
	} else if balance < 0 {
		return nil, fmt.Errorf("account cannot be created: %w", ErrInvalidAmount)
	}
	return &Account{
		name:    name,
		balance: balance,
	}, nil
}

func (a *Account) GetBalance() Paise {
	return a.balance
}
func (a *Account) GetName() string {
	return a.name
}
func (a *Account) Deposit(amount Paise) error {
	if amount <= 0 {
		return fmt.Errorf("deposit %c%0.2f to %s failed: %w", Rupee, float64(amount)/100, a.name, ErrInvalidAmount)
	}
	a.balance = a.balance + amount
	return nil
}

func (a *Account) Withdraw(amount Paise) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw %c%0.2f from %s failed: %w", Rupee, float64(amount)/100, a.name, ErrInvalidAmount)
	} else if amount > a.balance {
		return fmt.Errorf("withdraw %c%0.2f from %s failed: %w", Rupee, float64(amount)/100, a.name, ErrInsufficientBalance)
	}
	a.balance = a.balance - amount
	return nil
}

func (a *Account) Transfer(b *Account, amount Paise) error {
	if b == nil {
		return fmt.Errorf("transfer of %c%0.2f from %s failed: %w", Rupee, float64(amount)/100, a.name, ErrInvalidAccount)
	} else if a == b {
		return ErrTransferWithinSameAccounts
	} else if amount <= 0 {
		return fmt.Errorf("transfer %c%0.2f from %s to %s failed: %w", Rupee, float64(amount)/100, a.name, b.name, ErrInvalidAmount)
	} else if a.balance < amount {
		return fmt.Errorf("transfer %c%0.2f from %s to %s failed: %w", Rupee, float64(amount)/100, a.name, b.name, ErrInsufficientBalance)
	}
	b.balance = b.balance + amount
	a.balance = a.balance - amount
	return nil
}
