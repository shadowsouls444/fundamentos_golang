package main

import "fmt"

func flujo() {

	// IF, ELSE IF, SWITCH
	edad := 15

	if edad >= 18 {
		fmt.Println("Eres mayor de edad")

		// SEGUNDA COMPROBACION EN CASO DE QUE NO SE CUMPLA LA CONDICION IF
		// COMPRUEBA SI EDAD ES MAYOR A 18 Y SI EDAD ES MAYOR A 0
	} else if edad < 18 && edad > 0 {
		fmt.Println("Eres menor de edad")
	} else {
		fmt.Println("Es un numero negativo")
	}

	//SWITCH
	dia := "Lunes"

	switch dia {

	case "Lunes":
		fmt.Println("Inicio de semana")

	case "Viernes":
		fmt.Println("Casi fin de semana")

	default:
		fmt.Println("Otro dia")

	}

	// BUCLE

	//FOR CONVENCIONAL
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	//FOR COMO WHILE
	i := 0
	for i <= 5 {
		fmt.Println(i)
		i++
	}

	e := 0
	for e < 5 {
		i++
		if e < 3 {
			continue // PARA SALTARSE LA ITERACION
		}

		break // PARA ROMPER EL BUCLE
	}

	/*
		valor := true
		i := 0
		for valor == true {

			if i > 5 {
				valor = false
			}

			fmt.Println(i)
			i++
		}
	*/
}
