package main

import (
	"fmt"
)

// Si se desconocido el tipo de dato en la interface usar type switch
func doSomething(i interface{}) {

	switch v := i.(type) {

	case int:
		fmt.Println("Integer: ", v)

	case string:
		fmt.Println("String: ", v)

	default:
		fmt.Println("Tipo de dato desconocido")

	}

}

func mainAssertionType() {

	doSomething(10)
	doSomething("Buenos dias")

}
