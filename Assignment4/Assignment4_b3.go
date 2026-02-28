package main

import "fmt"

type Array struct {
	arr [5]int
}


func (a *Array) copyElements(source [5]int) {
	for i := 0; i < len(source); i++ {
		a.arr[i] = source[i]
	}
}

func main() {

	var source [5]int
	var destination Array

	
	fmt.Println("Enter 5 elements:")
	for i := 0; i < 5; i++ {
		fmt.Scan(&source[i])
	}

	
	destination.copyElements(source)

	
	fmt.Println("Copied Array Elements:")
	for i := 0; i < 5; i++ {
		fmt.Print(destination.arr[i], " ")
	}
}