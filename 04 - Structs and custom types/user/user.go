package user

import (
	"fmt"
	"time"
)

type User struct {
	FirstName string
	LastName  string
	Birthdate string
	age       int
	CreatedAt time.Time
}

func (u User) OutputUserDetails() {
	fmt.Println(u.FirstName) // u is like "this"
	fmt.Println(u.LastName)
	fmt.Println(u.Birthdate)
	fmt.Println(u.CreatedAt)
}

// Mutation methods
func (u *User) ClearUserName() {
	(*u).FirstName = ""
	(*u).LastName = ""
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
