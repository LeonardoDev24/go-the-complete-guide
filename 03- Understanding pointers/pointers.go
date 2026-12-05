package main

import "fmt"

func main() {
	var age int = 32

	var agePointer *int = &age // creating a pointer

	fmt.Println("Age: ", age)
	fmt.Println("Age pointer: ", agePointer)

	var adultYears int = getAdultYears(agePointer)
	fmt.Print(adultYears)
}

func getAdultYears(age *int) int {
	return *age - 18
}
