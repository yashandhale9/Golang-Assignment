package main

import "fmt"


type student struct {
	rollNo int
	name   string
	class  string
	marks  float64
}

func (s *student) show() {
	fmt.Println("Student Details:")
	fmt.Println("Roll No :", s.rollNo)
	fmt.Println("Name    :", s.name)
	fmt.Println("Class   :", s.class)
	fmt.Println("Marks   :", s.marks)
}

func main() {

	
	s1 := student{
		rollNo: 1,
		name:   "Yash",
		class:  "TYBCA",
		marks:  90.00,
	}

	
	s1.show()   
}