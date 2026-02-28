package main

import (
	"fmt"
	"sort"
)


type Student struct {
	rollno     int
	name       string
	percentage float64
}


type StudentList struct {
	students []Student
}


func (s *StudentList) displayDescending() {


	sort.Slice(s.students, func(i, j int) bool {
		return s.students[i].percentage > s.students[j].percentage
	})

	fmt.Println("\nStudent Details (Descending Order of Percentage):")
	for _, v := range s.students {
		fmt.Println("Roll No:", v.rollno,
			" Name:", v.name,
			" Percentage:", v.percentage)
	}
}

func main() {

	var n int
	fmt.Print("Enter number of students: ")
	fmt.Scan(&n)

	sl := StudentList{}


	for i := 0; i < n; i++ {
		var s Student
		fmt.Println("\nEnter details of student", i+1)
		fmt.Print("Roll No: ")
		fmt.Scan(&s.rollno)
		fmt.Print("Name: ")
		fmt.Scan(&s.name)
		fmt.Print("Percentage: ")
		fmt.Scan(&s.percentage)

		sl.students = append(sl.students, s)
	}

	
	sl.displayDescending()
}