package main

import "fmt"

func main() {
	numeros := []int{5, 8, 2, 10, 3}
	res1 := mayor(numeros)
	res2 := menor(numeros)
	res3, suma := promedio(numeros) // asi manejamos el retorno de dos valores

	fmt.Printf("Mayor: %d\nMenor: %d\nPromedio: %.2f\nSuma: %.2f\nLargo: %d\n", res1, res2, res3, suma, len(numeros))
}

func mayor(num []int) int {
	mayor := num[0]
	// Clave valor
	for _, i := range num {
		if i > mayor {
			mayor = i
		}
	}
	return mayor
}
func menor(num []int) int {
	menor := num[0]
	// Clave valor
	for _, i := range num {
		if i < menor {
			menor = i
		}
	}
	return menor
}

func promedio(num []int) (float64, float64) {
	suma := 0.0
	var promedio float64
	for _, i := range num {
		suma += float64(i)
	}
	promedio = suma / float64(len(num))
	return promedio, suma
}
