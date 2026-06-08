package main

import (
	"fmt"
	"math/rand"
)

func esPar(n []int) bool {
	for num := range n {
		if n[num]%2 == 0 {
			return true
		}
	}
	return false
}

func num_aletorio() int {
	return rand.Intn(100)
}

func origininal() {
	var numeros []int
	for i := 0; i < 10; i++ {
		numeros = append(numeros, num_aletorio())
	}

	fmt.Println(esPar(numeros))
	fmt.Println(numeros)
}
