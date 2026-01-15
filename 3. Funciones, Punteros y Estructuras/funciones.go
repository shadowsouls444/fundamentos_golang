package main

import "fmt"

//Se tiene que indicar los tipos de los parametros como el tipo de retorno
func sayHello(name string) string {
	return fmt.Sprintf("Hola, %s", name)
}

func funciones() {

	// Funciones anonimas (se autoejecutan)
	func(edad int) {
		fmt.Printf("Tu edad es %d", edad)
		fmt.Println("")
	}(20)

	// Otro tipo de funciones anonimas (closures)
	// Pueden capturar y recordar las funciones que fueron capturadas
	message := "Hola, go"
	func() {
		fmt.Println(message)
	}()

	// Para llamar a otra funcion
	hello := sayHello("Angel")
	fmt.Println(hello)

}
