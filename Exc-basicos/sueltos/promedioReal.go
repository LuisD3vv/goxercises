package main

import "fmt"

func mayor(s []float64) float64 {
	mayor := s[0]
	for i := 0; i < len(s); i++ {
		if s[i] > mayor {
			mayor = s[i]
		}
	}
	return mayor
}

func menor(s []float64) float64 {
	menor := s[0]
	for i := 0; i < len(s); i++ {
		if s[i] < menor {
			menor = s[i]
		}
	}
	return menor
}

func promedio(s []float64) float64 {
	var suma float64
	for i := 0; i < len(s); i++ {
		suma += s[i]
	}
	return suma / float64(len(s))
}

func datos() {
	notas := []float64{7.5, 8.0, 6.2, 9.1}
	fmt.Printf("Nota mayor: %.2f\n", mayor(notas))
	fmt.Printf("Nota menor: %.2f\n", menor(notas))
	fmt.Printf("Promedio: %.2f\n", promedio(notas))
}
