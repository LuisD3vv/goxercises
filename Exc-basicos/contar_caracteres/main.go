package main

import (
	"fmt"
	"strings"
)

func contar_palabras(cadena string) int {
	var conteo int
	/* Split regresa un slice de los elementos separados con el separador que se coloco
		for indice,value := range es como el enumerate en python, igual podemos ignorar valores:
	for valor1, _ := range{fmt.Printf("Valor1: %d\n",valor1)}
	for _, valor2 := range{fmt.Printf("Valor1: %d\n",valor2)}
	o ambos
	for valor1, valor2 := range{fmt.Printf("Valor1: %d\nvalor2: %d\n",valor1,valor2)}
	*/
	for indice, palabra := range strings.Split(cadena, " ") {
		fmt.Printf("indice: %d Palabra: %s\n", indice, palabra)
		conteo++
	}
	return conteo
}

func main() {
	cadena := "Go es un lenguaje muy rapido"
	resultado := contar_palabras(cadena)
	fmt.Printf("Cantidad de palabras: %d\n", resultado)
}
