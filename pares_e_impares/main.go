package main

import (
	"fmt"
)

func verificar(n int) {
	if n%2 == 0 {
		fmt.Println("El numero es par")
	} else {
		fmt.Println("El numero es impar")
	}
}

func main() {

	var numero int

	for {
		fmt.Print("Ingresa el numero a analizar: ")
		fmt.Scanln(&numero)
		if numero == 0 {
			fmt.Println("Has salido")
			break
		}
		verificar(numero)

	}

}
