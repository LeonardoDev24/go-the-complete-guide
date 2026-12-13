package main

import (
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthdate string
	age       int
	createdAt time.Time
}

func (u User) outputUserDetails() {
	fmt.Println(u.firstName) // u is like "this"
	fmt.Println(u.lastName)
	fmt.Println(u.birthdate)
	fmt.Println(u.createdAt)
}

// Mutation methods
func (u *User) ClearUserName() {
	(*u).firstName = ""
	(*u).lastName = ""
}

// Constructor
func NewUser(firstName, lastName, birthdate string) User {
	user := User{
		firstName,
		lastName,
		birthdate,
		34,
		time.Now(),
	}

	return user
}
