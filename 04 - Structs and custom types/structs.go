package main

import (
	"fmt"
	"time"
)

func main() {
	userFirstName := getUserData("Enter your first name: ")
	userLastName := getUserData("Enter your last name: ")
	userBirthdate := getUserData("Enter your birthday: ")

	var appUser User = User{
		userFirstName,
		userLastName,
		userBirthdate,
		34,
		time.Now(),
	}

	appUser.outputUserDetails()
	appUser.ClearUserName()
	appUser.outputUserDetails()
}

func getUserData(inputText string) string {
	fmt.Print(inputText)
	var value string
	fmt.Scan(&value)
	return value
}
