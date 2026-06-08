package main

import "fmt"

func contar_caracteres(cadena string) map[rune]int {
	/*
		Rune es de tipo rune, es un alias de int32 y representa un punto
		de codigo unicode (un solo caracter), el tipo int es un tipo entero
		generalmente uliziado para contar ocurrencias o asignar un valor numerico


		permite manejar cartacteres independientemnete de su tamano en bytes

		Es ideal para anagramas, validación de caracteres o procesamiento de texto
	*/
	contador := make(map[rune]int)
	for _, palabra := range cadena {
		contador[palabra]++
	}
	return contador
}

func main() {
	cadena := "Go es un lenguaje muy rapido"
	for char, count := range contar_caracteres(cadena) {
		fmt.Printf("Caracter: %c Frecuencia: %d\n", char, count)

	}
}
