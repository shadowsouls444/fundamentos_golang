package main

import "fmt"

func estructura_datos() {

	//LAS ESTRUCTURA DE DATOS SON FUNDAMENTALES PARA TRABAJAR CON COLECCIONES DE DATOS

	// Arrays (TIENEN UN TAMAÑO FIJO Y TODOS SUS ELEMENTOS DEBEN SER DEL MISMO TIPO)

	// 1. le indicamos que es una variable (var)
	// 2. indicamos el nombre del array
	// 3. indicamos la cantidad de elementos junto con el tipo de dato del array con corchete []int o []string
	var numeros [5]int

	//Para añadir un elemento al array
	// 1. Indicamos la posicion del array dentro del corchete [0]
	// 2. le indicamos el valor a agregar
	numeros[0] = 10

	// Los arrays al tener un limite nunca puedes añadir un elemento que pase del limite del indice

	fmt.Println(numeros[0]) // Para acceder al valor del elemento por posicion, output: 10

	// SLICE (SON DINAMICOS YA QUE PUEDEN CRECER O REDUCIR SU TAMAÑO)
	// Para declarar un slice
	lista := []int{1, 2, 3, 6}

	//Para añadir elementos a un slice
	//El append siempre lo añade al posicion final del slice
	lista = append(lista, 3)

	fmt.Println(lista)

	//Para cortar el slice por posicion
	// inicio → índice inclusive (se incluye el elemento en esa posición)
	// fin → índice exclusivo (no se incluye el elemento en esa posición)
	parte := lista[1:3]

	fmt.Println(parte) // output: [2, 3]

	// MAPAS (Son estructuras de datos que guardan por pares, clave, valor)
	// Utiles para asociar datos entre si de forma rapida

	// Creamos un mapa usando la función `make`
	// Un mapa en Go es como un diccionario: asocia claves (keys) a valores (values)
	// Sintaxis: make(map[TipoDeClave]TipoDeValor)
	edades := make(map[string]int)

	// Añadimos un valor al mapa
	// La clave (key) es "Roberto", y el valor (value) es 32
	edades["Roberto"] = 32

	// Para acceder al valor asociado a una clave, usamos la misma sintaxis
	// edades["Roberto"] nos devuelve 32
	fmt.Println(edades["Roberto"]) // output: 32

	//Iterar sobre los elementos de clave valor de un map
	edades["Carlos"] = 50
	edades["Maria"] = 35
	edades["Sebastian"] = 65

	/*
			for clave, valor := range mapa {
			// hacer algo con clave y valor
		}
	*/

	for nombre, edad := range edades {
		fmt.Printf("%s tiene %d años \n", nombre, edad)
	}
}
