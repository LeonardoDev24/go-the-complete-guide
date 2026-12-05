package main

import "fmt"

func main() {
	var age int = 32

	var agePointer *int = &age // creating a pointer

	fmt.Println("Age: ", age)
	fmt.Println("Age pointer: ", agePointer)
	// fmt.Print(getAdultYears(age))
}

func getAdultYears(age int) int {
	return age - 18
}
