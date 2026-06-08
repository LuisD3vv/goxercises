package main

import "fmt"

// Asi con un puntero modificamos el contenido original y le agregamos los elementos por el append
func regresarPorDos(s *[]int) {
	// aqui si se necesita pasar la direccion porque el slice esta totalmente vacio y creado con make
	*s = append(*s, 1, 2, 3)
}

func modificarslice() {
	prueba := make([]int, 0, 3)

	regresarPorDos(&prueba)
	fmt.Println(prueba)
}
