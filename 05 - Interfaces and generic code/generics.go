package main

import "fmt"

func Add[T string | int | float64](a, b T) T {
	return a + b
}

func DoSomething[T string, K int](a T) K {
	fmt.Println(a)
	return 0
}
