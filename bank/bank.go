package main

import "fmt"

func main() {
	fmt.Println("Welcome to Go Bank!")
	var accountBalance float64 = 1000.00
	for {
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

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
				return
			}
			accountBalance += deposit
			fmt.Println("Amount updated! new balance: ", accountBalance)
		case 3:
			fmt.Print("Your withdraw: ")
			var withdraw float64
			fmt.Scan(&withdraw)
			if withdraw > accountBalance {
				fmt.Println("Withdrawl amount exceeded total amount", accountBalance)
				return
			}
			accountBalance -= withdraw
			fmt.Println("Amount updated! new balance: ", accountBalance)
		default:
			fmt.Println("Good bye!")
		}
	}
	fmt.Println("Thanks for choosing our bank!")
}
