package main

import "fmt"

func main() {
	var age int = 32
	fmt.Print("Age: ", age)
	fmt.Print(getAdultYears(age))
}

func getAdultYears(age int) int {
	return age - 18
}
