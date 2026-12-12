package main

import "time"

type User struct {
	firstName string
	lastName  string
	birthdate string
	age       int
	createdAt time.Time
}
