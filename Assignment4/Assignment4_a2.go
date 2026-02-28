package main

import "fmt"

type Numbers struct {
	num1 int
	num2 int
}

func (n Numbers) Multiply() int {
	return n.num1 * n.num2
}

func main() {
	var a, b int

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)

	fmt.Print("Enter second number: ")
	fmt.Scan(&b)

	obj := Numbers{num1: a, num2: b}

	result := obj.Multiply()

	fmt.Println("Multiplication is:", result)
}