package main

import (
	"fmt"
	"sync"
)

// Recibe WaitGroup como primer parametro y el segundo parametro lo que queremos mostrar en la consola
func printMessage(wg *sync.WaitGroup, message string) {
	defer wg.Done() // Indica que la goroutine ha terminado
	fmt.Println(message)
}

func goRoutine() {

	//Las go routines sirven para realizar tareas simultaneas
	// una go routine es un hilo
	// Para que funcione una go routine se tiene que sincronizar
	// se sync.WaitGroup para sincronizar go routines
	var wg sync.WaitGroup
	wg.Add(1)                                        // Añade una goroutine al WaitGroup
	go printMessage(&wg, "Hola desde una goroutine") // Ejemplo de una go routine
	wg.Wait()                                        // Espera a que todas las goroutines terminen
	fmt.Println("Hola desde la funcion principal")

}
