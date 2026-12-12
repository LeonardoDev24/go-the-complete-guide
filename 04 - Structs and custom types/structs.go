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

	outpurUserDetails(&appUser)
}

func getUserData(inputText string) string {
	fmt.Println(inputText)
	var value string
	fmt.Scan(&value)
	return value
}

func outpurUserDetails(u *User) {
	fmt.Println((*u).lastName) // dereferencing pointer
	fmt.Println(u.lastName)    // shortcut allowed by Go
	fmt.Println(u.birthdate)
	fmt.Println(u.createdAt)
}
