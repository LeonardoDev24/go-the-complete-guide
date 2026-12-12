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
		firstName: userFirstName,
		lastName:  userLastName,
		birthdate: userBirthdate,
		age:       34,
		createdAt: time.Now(),
	}
	fmt.Println(appUser.firstName)

	fmt.Println(userFirstName, userLastName, userBirthdate)
}

func getUserData(inputText string) string {
	fmt.Println(inputText)
	var value string
	fmt.Scan(&value)
	return value
}
