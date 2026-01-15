package main

import (
	"fmt"
	"strconv"
)

func conversion() {

	// CONVERSION DE DATOS EXPLICITA
	a := 10

	// Para convertir la variable "a" en float64
	b := float64(a)

	// Para convertir "b" a int
	c := int(b)

	fmt.Println(c)

	//Convertir de un string a un entero
	/*
			id := "10"
			i := int(id)


			fmt.Println(i)

		DARA ERROR YA QUE SOLO PERMITE CONVERSION DE TIPOS NUMEROS ENTRE SI DE INT A FLOAT O DE FLOAT A INT
	*/

	// Para pasar de string a int
	id := "10"

	// Con el paquete strconv con su funcion Atoi permite pasar de un string a un int
	// Retorna dos valores el numero y el error (numero, err)
	numero, _ := strconv.Atoi(id)

	fmt.Println(numero)

}
