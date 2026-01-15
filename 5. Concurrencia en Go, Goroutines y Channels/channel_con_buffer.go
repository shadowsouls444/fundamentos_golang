package main

import "fmt"

func channelBuffer() {

	// Un canal CON buffer permite enviar valores sin bloquear
	// mientras el buffer no esté lleno.
	// El número 2 indica que el canal puede almacenar 2 strings.
	messages := make(chan string, 2)

	// Enviamos el primer valor al canal
	// No se bloquea porque el buffer aún tiene espacio
	messages <- "Hola"

	// Enviamos el segundo valor al canal
	// Tampoco se bloquea porque el buffer tiene capacidad para 2 valores
	messages <- "Mundo"

	// Recibimos el primer valor del canal (FIFO)
	// El valor "Hola" sale del buffer
	fmt.Println(<-messages)

	// Recibimos el segundo valor del canal
	// El valor "Mundo" sale del buffer
	fmt.Println(<-messages)
}
