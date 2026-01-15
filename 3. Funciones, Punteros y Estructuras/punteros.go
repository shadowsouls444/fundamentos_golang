package main

import "fmt"

// cambiarValor recibe un puntero a un entero (*int)
// Esto significa que recibe la dirección de memoria de una variable, no su copia
func cambiarValor(p *int) {

	// *p se llama desreferencia
	// Permite acceder al valor que está almacenado en la dirección que apunta el puntero
	// Aquí cambiamos directamente el valor de la variable original
	*p = 42
}

func puntero() {
	// Declaramos una variable x con valor 10
	x := 10

	// Llamamos a la función cambiarValor
	// Con &x le pasamos la dirección de memoria de x
	// Esto permite que cambiarValor modifique x directamente
	cambiarValor(&x)

	// Imprimimos x
	// Aunque x se declaró como 10, la función cambió su valor a 42
	fmt.Println(x) // Salida: 42
}
