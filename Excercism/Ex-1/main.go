package main

import "fmt"

const OvenTime = 40 // el tiempo debe ser exacto como ellos piden

func RemainingOvenTime(actualMinutesinOven int) int {
	// Tiempo restante actual
	return OvenTime - actualMinutesinOven
}

func PreparationTime(numberOfLayers int) int {
	// tiempo de preparacion extra por capa extra
	return numberOfLayers * 2
}

func ElapsedTime(numberOfLayers, actualMinutesinOven int) int {
	//  tiempo total
	return PreparationTime(numberOfLayers) + actualMinutesinOven
}

func main() {
	fmt.Println(PreparationTime(1))
	fmt.Println(ElapsedTime(4, 8))
}
