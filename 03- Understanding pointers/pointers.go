package main

import "fmt"

func main() {
	var age int = 32

	var agePointer *int = &age // creating a pointer

	fmt.Println("Age: ", age)
	fmt.Println("Age pointer: ", agePointer)

	editAgeToAdultYears(agePointer)
	fmt.Println("Age: ", age)
}

func editAgeToAdultYears(age *int) {
	*age = *age - 18 // mutating values
}
