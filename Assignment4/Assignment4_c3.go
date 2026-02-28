
package main

import "fmt"


type Shape interface {
	Area() float64
}


type Color interface {
	ColorName() string
}


type ColoredShape interface {
	Shape
	Color
}

type Rectangle struct {
	length float64
	width  float64
	color  string
}


func (r Rectangle) Area() float64 {
	return r.length * r.width
}


func (r Rectangle) ColorName() string {
	return r.color
}

func main() {

	var cs ColoredShape

	r := Rectangle{
		length: 10,
		width:  5,
		color:  "Red",
	}


	cs = r

	fmt.Println("Area:", cs.Area())
	fmt.Println("Color:", cs.ColorName())
}