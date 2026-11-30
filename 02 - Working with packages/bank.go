package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accountBalanceFile string = "balance.txt"

func Banking() {
	var accountBalance, err = getFloatFromFile(accountBalanceFile)

	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("--------------")
		panic("Can't continue. Sorry")
	}

	fmt.Println("Welcome to Go Bank!")

	for {
		presentOptions()

		var choice int
		fmt.Print("Your choice: ")
		fmt.Scan(&choice)

		if choice == 1 {
			fmt.Printf("Your balance is %.2f\n", accountBalance)
		} else if choice == 2 {
			fmt.Print("Enter your deposit amount: ")
			var depositAmount float64
			fmt.Scan(&depositAmount)

			if depositAmount <= 0 {
				fmt.Println("Invalid amount. Must be greater than 0.")
				// return
				continue
			}

			accountBalance += depositAmount
			writeFloatToFile(accountBalanceFile, accountBalance)
			fmt.Printf("Balance updated! New amount: %.2f\n", accountBalance)
		} else if choice == 3 {
			fmt.Print("Enter your withdrawal amount: ")
			var withdrawalAmount float64
			fmt.Scan(&withdrawalAmount)

			if withdrawalAmount <= 0 {
				fmt.Println("Invalid amount. Must be greater than 0.")
				// return
				continue
			}

			if withdrawalAmount > accountBalance {
				fmt.Println("You can't withdraw more than you have")
				// return
				continue
			}

			accountBalance -= withdrawalAmount
			writeFloatToFile(accountBalanceFile, accountBalance)
			fmt.Printf("Balance updated! New amount: %.2f\n", accountBalance)
		} else {
			fmt.Println("Goodbye!")
			break
		}
	}

	fmt.Println("Thanks for choosing our bank!")
}

func writeFloatToFile(fileName string, value float64) {
	var valueText string = fmt.Sprint(value)
	var valueByte []byte = []byte(valueText)
	os.WriteFile(fileName, valueByte, 0644)
}

func getFloatFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println(err.Error())
		return 0, errors.New("Failed to find file.")
	}

	var valueText string = string(data)
	value, err := strconv.ParseFloat(valueText, 64)

	if err != nil {
		return 0, errors.New("Failed to parse stored value.")
	}

	return value, nil
}
