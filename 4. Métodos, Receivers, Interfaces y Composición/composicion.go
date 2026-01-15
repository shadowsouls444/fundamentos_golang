package main

import "fmt"

//Para herencia
type Engine struct {
	Horsepower int
}

type Car struct {
	Make  string
	Model string
	Engine
}

func (e Engine) Start() {
	fmt.Println("El motor comenzo con", e.Horsepower, "de poder")
}

func mainComposicion() {

	car := Car{
		Make:  "Toyota",
		Model: "2010",
		Engine: Engine{
			Horsepower: 202390,
		},
	}

	fmt.Println("Car: ", car.Make, car.Model)
	fmt.Println("Horsepower", car.Horsepower)

	car.Start()

}
