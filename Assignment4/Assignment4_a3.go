package main

import "fmt"


type author struct {
	name    string
	branch  string
	college string
	id      int
}


func (a author) show() {
	fmt.Println("Author Details:")
	fmt.Println("Name    :", a.name)
	fmt.Println("Branch  :", a.branch)
	fmt.Println("College :", a.college)
	fmt.Println("ID      :", a.id)
}

func main() {

	
	a1 := author{
		name:    "Yash Andhale",
		branch:  "TYBCA (Science)",
		college: "SPPU",
		id:      101,
	}

	a1.show()
}