package main

import "fmt"

type Shape interface {
	Area() float64
}

type Square struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

// Con que llame el mismo metodo que la interfaz ya lo implementa explicitamente
func (s Square) Area() float64 {
	return s.Width * s.Height
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func printArea(s Shape) {
	fmt.Println("Area: ", s.Area())
}

func mainInterface() {

	square := Square{Width: 60, Height: 20}
	circle := Circle{Radius: 5.60}

	printArea(square)
	printArea(circle)
}
