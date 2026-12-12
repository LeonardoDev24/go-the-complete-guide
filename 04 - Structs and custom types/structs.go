package main

import "fmt"

func main() {
	firstName := getUserData("Enter your first name: ")
	lastName := getUserData("Enter your last name: ")
	birthday := getUserData("Enter your birthday: ")

	fmt.Println(firstName, lastName, birthday)
}

func getUserData(inputText string) string {
	fmt.Println(inputText)
	var value string
	fmt.Scan(&value)
	return value
}
