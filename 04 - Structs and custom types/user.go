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
	fmt.Println(u.lastName) // u is like "this"
	fmt.Println(u.lastName)
	fmt.Println(u.birthdate)
	fmt.Println(u.createdAt)
}
