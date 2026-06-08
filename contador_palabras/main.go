package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func contarPalabras(cadena string) int {
	var conteo_frases int
	// indice - palabra
	for _, valor := range strings.Split(cadena, " ") {
		fmt.Println(valor)
		conteo_frases++
	}
	return conteo_frases
}

func main() {
	var resultado int

	fmt.Print("Introduce una cadena: ")
	// generar el bufio
	scanner := bufio.NewScanner(os.Stdin)
	// generar el scanner
	if scanner.Scan() {
		// leer la cadena
		cadena := scanner.Text()
		resultado = contarPalabras(cadena)
		fmt.Println(resultado)
	}
}
