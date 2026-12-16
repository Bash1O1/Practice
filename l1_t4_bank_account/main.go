package main

import (
	"errors"
	"fmt"

	"github.com/Bash1O1/Practice/l1_t4_bank_account/bank"
)

func displayPaise(amount bank.Paise) string {
	return fmt.Sprintf("%c%0.2f", bank.Rupee, float64(amount)/100)
}

func main() {

	// cases for account opening
	_, err := bank.NewAccount("", 20)
	if err != nil {
		fmt.Printf("Account creation case: empty name | %v\n", err)
	}
	_, err = bank.NewAccount("Joseph", -200)
	if err != nil {
		fmt.Printf("Account creation case: invalid amount | %v\n", err)
	}

	// cases for deposit
	depositAccount, _ := bank.NewAccount("Jane", 5000)
	balance := depositAccount.GetBalance()
	depositAmount := []bank.Paise{-25, 2000}
	depositCase := []string{"invalid", "valid"}
	for i := range depositAmount {
		err := depositAccount.Deposit(depositAmount[i])
		if err != nil {
			fmt.Printf("Deposit Case:%s | %v | balance before: %s after: %s\n", depositCase[i], err,
				displayPaise(balance), displayPaise(depositAccount.GetBalance()))
		} else {
			fmt.Printf("Deposit Case:%s | deposit amount updated | balance before: %s after: %s\n", depositCase[i],
				displayPaise(balance), displayPaise(depositAccount.GetBalance()))
		}
	}

	// cases for withdrawl
	withdrawlAccount, _ := bank.NewAccount("Jude", 2000)
	balance = withdrawlAccount.GetBalance()
	withdrawlAmount := []bank.Paise{-25, 2500, 1000}
	withdrawlCase := []string{"invalid", "insufficient", "valid"}
	for i := range withdrawlAmount {
		err := withdrawlAccount.Withdraw(withdrawlAmount[i])
		if err != nil {
			fmt.Printf("Withdrawl Case:%s | %v | balance before: %s after: %s\n", withdrawlCase[i], err,
				displayPaise(balance), displayPaise(withdrawlAccount.GetBalance()))
		} else {
			fmt.Printf("Deposit Case:%s | withdrawl successful | balance before: %s after: %s\n", withdrawlCase[i],
				displayPaise(balance), displayPaise(withdrawlAccount.GetBalance()))
		}
	}

	// cases for transfers
	baseAccount, _ := bank.NewAccount("Jason", 1500)
	basebalance := baseAccount.GetBalance()
	nilAccount, _ := bank.NewAccount("", 0) // Ignoring the error here since we need a nill account
	err = baseAccount.Transfer(nilAccount, 100)
	if err != nil && errors.Is(err, bank.ErrInvalidAccount) {
		fmt.Printf("Transfer Case: Invalid account | cannot transfer to an account that do not exist | balance before: %s after: %s\n",
			displayPaise(basebalance), displayPaise(baseAccount.GetBalance()))
	}
	err = baseAccount.Transfer(baseAccount, 100)
	if err != nil {
		fmt.Printf("Transfer Case: same account | %v | balance before: %s after: %s\n", err,
			displayPaise(basebalance), displayPaise(baseAccount.GetBalance()))
	}
	transferAccount, _ := bank.NewAccount("Julie", 200)
	transferAmount := []bank.Paise{-25, 2000, 200}
	transferbalance := transferAccount.GetBalance()
	transferCase := []string{"invalid", "insufficient", "valid"}
	for i := range transferAmount {
		err := baseAccount.Transfer(transferAccount, transferAmount[i])
		if err != nil {
			fmt.Printf("Transfer Case:%s | %v | %s's balance before: %s after: %s | %s's balance before: %s after: %s\n", transferCase[i], err,
				baseAccount.GetName(), displayPaise(basebalance), displayPaise(baseAccount.GetBalance()),
				transferAccount.GetName(), displayPaise(transferbalance), displayPaise(transferAccount.GetBalance()))
		} else {
			fmt.Printf("Transfer Case:%s | transfer successful | %s's balance before: %s after: %s | %s's balance before: %s after: %s\n", transferCase[i],
				baseAccount.GetName(), displayPaise(basebalance), displayPaise(baseAccount.GetBalance()),
				transferAccount.GetName(), displayPaise(transferbalance), displayPaise(transferAccount.GetBalance()))
		}
	}

}
