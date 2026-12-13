package main

import (
	"fmt"

	"example.com/structs-custom-types/user"
)

func main() {
	userFirstName := getUserData("Enter your first name: ")
	userLastName := getUserData("Enter your last name: ")
	userBirthdate := getUserData("Enter your birthday: ")

	var appUser user.User = user.NewUser(userFirstName, userLastName, userBirthdate)

	appUser.OutputUserDetails()
	appUser.ClearUserName()
	appUser.OutputUserDetails()
}

func getUserData(inputText string) string {
	fmt.Print(inputText)
	var value string
	fmt.Scan(&value)
	return value
}
