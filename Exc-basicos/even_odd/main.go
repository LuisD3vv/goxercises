package main

import "fmt"

func par(nums []int) []int {
	valores := []int{}
	for _, i := range nums {
		if i%2 == 0 {
			valores = append(valores, i)
		}
	}
	return valores
}

func impar(nums []int) []int {
	valores := []int{}
	for _, i := range nums {
		if i%2 != 0 {
			valores = append(valores, i)
		}
	}
	return valores
}

func main() {
	numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	resultado_1 := par(numeros)
	resultado_2 := impar(numeros)

	fmt.Printf("Pares %v\n", resultado_1)
	fmt.Printf("impares %v\n", resultado_2)
}
