package main

import "fmt"

func operadores() {

	//OPERADORES MATEMATICOS
	a := 10
	b := 3

	suma := a + b
	resta := a - b
	multiplicacion := a * b
	division := a / b
	residuo := a % b

	fmt.Println("OPERADORES MATEMATICOS")
	fmt.Println("Suma:", suma)
	fmt.Println("Resta:", resta)
	fmt.Println("Multiplicación:", multiplicacion)
	fmt.Println("División:", division)
	fmt.Println("Residuo:", residuo)

	//OPERADORES LOGICOS
	a_bool := true
	b_bool := false

	fmt.Println(a_bool && b_bool) // FALSE
	fmt.Println(a_bool || b_bool) // TRUE
	fmt.Println(!a_bool)          // FALSE

	//OPERADORES CONDICIONALES
	x := 5
	y := 10

	fmt.Println("OPERADORES CONDICIONALES")
	fmt.Println(x == y) // FALSE
	fmt.Println(x != y) // TRUE
	fmt.Println(x < y)  // TRUE
	fmt.Println(x > y)  // FALSE
	fmt.Println(x >= y) // FALSE
	fmt.Println(x <= y) // TRUE
}
