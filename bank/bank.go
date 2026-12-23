package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

var balanceFile = "balance.txt"

func readFromFile() (float64, error) {
	balance, err := os.ReadFile(balanceFile)
	if err != nil {
		return 1000, errors.New("Unable to read balance file")
	}
	balanceText := string(balance)
	balanceFloat, err := strconv.ParseFloat(balanceText, 64)
	if err != nil {
		return 1000, errors.New("Unable to parse the stored balance.")
	}
	return balanceFloat, nil
}

func updateBalance(amount float64) {
	amountString := fmt.Sprint(amount)
	os.WriteFile("balance.txt", []byte(amountString), 0644)
}

func main() {
	fmt.Println("Welcome to Go Bank!")
	var accountBalance, err = readFromFile()
	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("-------------")
		panic("Sorry, could not continue.")
	}
	for {
		PresentOptions()
		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)
		fmt.Println("Your choice ", choice)
		switch choice {
		case 1:
			fmt.Println("Your account balance is: ", accountBalance)
		case 2:
			fmt.Print("Your deposit: ")
			var deposit float64
			fmt.Scan(&deposit)
			if deposit <= 0 {
				fmt.Println("Invalid Amount! Please enter a valid amount.")
				continue
			}
			accountBalance += deposit
			updateBalance(accountBalance)
			fmt.Println("Amount updated! new balance: ", accountBalance)
		case 3:
			fmt.Print("Your withdraw: ")
			var withdraw float64
			fmt.Scan(&withdraw)
			if withdraw > accountBalance {
				fmt.Println("Withdrawl amount exceeded total amount", accountBalance)
				continue
			}
			accountBalance -= withdraw
			updateBalance(accountBalance)
			fmt.Println("Amount updated! new balance: ", accountBalance)
		default:
			fmt.Println("Good bye!")
			return
		}
	}
	fmt.Println("Thanks for choosing our bank!")
}
