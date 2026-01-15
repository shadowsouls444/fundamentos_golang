package main

import "fmt"

//Struct es una coleccion de campos que agrupa datos bajo un mismo nombre

//Definimos un struc person
type Person struct {
	Name string
	Age  int
}

type Country struct {
	Name     string
	latitude int
}

//Aqui se hace composicion con country
type City struct {
	Name    string
	Year    int
	Country Country
}

func mainStruct() {
	person := Person{Name: "Roberto", Age: 32}
	fmt.Println(person)
	fmt.Println(person.Name)
	fmt.Println(person.Age)

	city := City{
		Name: "Bogota",
		Year: 1990,
		Country: Country{
			Name:     "Colombia",
			latitude: 11000,
		},
	}

	fmt.Println(city)
}
