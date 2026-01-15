package main

import "fmt"

type Rectangle struct {
	Width  float64
	Height float64
}

// En go los metodos pueden tener receivers

func (r Rectangle) Perimeter() float64 {
	r.Width = 20 // Este cambio no afecta al valor original fuera del metodo
	return 2 * (r.Width + r.Height)
}

func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

func mainRectangle() {

	//Hacemos una instancia de la estructura
	r := Rectangle{Width: 10, Height: 5}
	r1 := Rectangle{Width: 50, Height: 25}
	r1.Scale(5.6)

	//Llamamos a la funcion de a estructura
	fmt.Println("Perimetro", r.Perimeter())
	fmt.Println("Perimetro", r1)
}
