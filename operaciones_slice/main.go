package main

import "fmt"

func mayor(s []int) int {
	mayor := s[0]
	for i := 0; i < len(s); i++ {
		if s[i] > mayor {
			mayor = s[i]
		}
	}
	return mayor
}

func menor(s []int) int {
	menor := s[0]
	for i := 0; i < len(s); i++ {
		if s[i] < menor {
			menor = s[i]
		}
	}
	return menor
}

func promedio(s []int) (int, int) {
	var suma int
	for i := 0; i < len(s); i++ {
		suma += s[i]
	}
	return suma, suma / int(len(s))
}
func main() {
	numeros := make([]int, 0, 10)
	var n int
	for i := 0; i < 10; i++ {
		fmt.Printf("Ingresa %d numero: ", i+1)
		fmt.Scanln(&n)
		numeros = append(numeros, n)
	}
	suma, promedio := promedio(numeros) // capturar dos retornos, o tambien error.
	fmt.Printf("El numero menor es: %d\n", menor(numeros))
	fmt.Printf("El numero mayor es: %d\n", mayor(numeros))
	fmt.Printf("El promedio es: %d y la suma %d\n", promedio, suma)
}
