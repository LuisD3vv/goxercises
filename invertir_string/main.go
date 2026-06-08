package main

import (
	"bufio"
	"fmt"
	"os"
)

func convertir_cadena(cadena string) {
	// crear el rune directamente sin for
	copia := []rune(cadena)

	// guardamos caracteres en un slice []rune

	reverso := make([]rune, 0)
	// asi guardamos desde el final de la cadena en lugar desde el inicio
	// es decir
	// n -> 0 en lugar de 0->n
	for i := len(copia) - 1; i >= 0; i-- {
		reverso = append(reverso, copia[i])
	}
	fmt.Println("Cadena invertida: ")
	for _, letra := range reverso {
		fmt.Printf("%c", letra)
	}
	fmt.Println()
}
func main() {
	fmt.Println("Introduce una cadena: ")
	// generar el bufio
	scanner := bufio.NewScanner(os.Stdin)
	// generar el scanner
	if scanner.Scan() {
		// leer la cadena
		cadena := scanner.Text()
		convertir_cadena(cadena)
	}

}
