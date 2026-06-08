package main

import "fmt"

func main() {
	var n int
	suma := 0

	fmt.Print("Ingresa n: ")
	fmt.Scanln(&n)

	fmt.Printf("Los numero de 1 hasta %d:\n", n)
	for i := 1; i < n+1; i++ {
		fmt.Println(i)
		suma += i
	}

	fmt.Printf("La suma es %d\n", suma)
	fmt.Printf("El promedio es %d\n", suma/n)
}
