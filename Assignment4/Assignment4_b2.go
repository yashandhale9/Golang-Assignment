
package main

import "fmt"

func checkType(i interface{}) {

	// Type switch
	switch v := i.(type) {

	case int:
		fmt.Println("Type is int")
		fmt.Println("Value:", v)

	case string:
		fmt.Println("Type is string")
		fmt.Println("Value:", v)

	case float64:
		fmt.Println("Type is float64")
		fmt.Println("Value:", v)

	default:
		fmt.Println("Unknown Type")
	}
}

func main() {

	checkType(10)
	checkType("Hello Go")
	checkType(3.14)
	checkType(true)
}