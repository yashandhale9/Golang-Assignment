package main

import "fmt"


type Person interface {
	show()
}


type Student struct {
	name string
	age  int
}


func (s Student) show() {
	fmt.Println("Name:", s.name)
	fmt.Println("Age :", s.age)
}

func main() {


	var p Person

	p = Student{name: "Yash", age: 22}


	p.show()

	
	s, ok := p.(Student)
	if ok {
		fmt.Println("\nUsing Type Assertion:")
		fmt.Println("Name:", s.name)
		fmt.Println("Age :", s.age)
	} else {
		fmt.Println("Type assertion failed")
	}
}