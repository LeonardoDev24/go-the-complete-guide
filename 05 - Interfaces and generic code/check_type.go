package main

import "fmt"

func CheckType(value any) {
	intValue, ok := value.(int)
	if ok {
		fmt.Printf("%d is an integer\n", intValue)
		return
	}

	floatValue, ok := value.(float64)
	if ok {
		fmt.Printf("%.2f is a float\n", floatValue)
		return
	}

	stringValue, ok := value.(string)
	if ok {
		fmt.Printf("%v is a string\n", stringValue)
	}
}
