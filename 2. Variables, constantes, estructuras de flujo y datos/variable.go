package main

import "fmt"

func variable() {

	//Definir variables
	var nombre string
	var edad int

	// Ingresar datos a las variables
	nombre = "Roberto"
	edad = 32

	// Mostrar datos de las variables en la consola
	fmt.Println(nombre)
	fmt.Println(edad)

	// Definir variables con la inferencia de tipos
	// Permitir el tipo de variable con el valor que se le asigna
	nombre_inferencia := "Roberto"
	edad_inferencia := 32

	fmt.Println(nombre_inferencia)
	fmt.Println(edad_inferencia)

	//Definir constantes (son valores que no pueden cambiar durante la ejecucion)
	const Pi = 3.14

	//Tipos de datos comunes
	var letra string
	var numero int
	var numero_decimal float64
	var condicion bool

	fmt.Println(letra)
	fmt.Println(numero)
	fmt.Println(numero_decimal)
	fmt.Println(condicion)

	//Hay dos tipos de float
	//Si no se especifica el tipo de float por defecto usara float64
	// float32 tiene 10 decimales de precision
	// float64 tiene 17 decimales de precision
	var num32 float32 = 3.141592653589793238
	var num64 float64 = 3.141592653589793238

	fmt.Println(num32) //mostrara 10 decimales
	fmt.Println(num64) //mostrara 17 decimales
}
