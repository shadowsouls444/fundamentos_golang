package main

import "fmt"

func mainChannel() {

	// En Go existen dos tipos de canales:
	// 1) Canales SIN buffer (bloqueantes)
	// 2) Canales CON buffer

	// Creamos un canal SIN buffer que transporta strings
	// make(chan string) crea un canal vacío que solo acepta valores string
	messages := make(chan string)

	// Lanzamos una goroutine (una función que corre en paralelo)
	go func() {

		// Enviamos un valor al canal
		// Esta línea SE BLOQUEA hasta que alguien reciba el valor del canal
		messages <- "Hola desde el channel"
	}()

	// Recibimos el valor del canal
	// Esta línea SE BLOQUEA hasta que el canal tenga un valor
	msg := <-messages

	// Imprimimos el mensaje recibido desde el canal
	fmt.Println(msg)
}
