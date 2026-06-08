package main

// annalyn para Excercism

import "fmt"

/*
Los valores booleanos en go estan predeclarados con el tipo bool, que incluye valores que pueden ser true or false, go soporta tres operadores logicos

&& (and)	It is true if both statements are true.
|| (or)	It is true if at least one statement is true.
! (not)	It is true only if the statement is false.
*/

// un buen codigo es la mejor documentacion.

var knightIsAwake = true
var archerIsAwake = false
var PrisonerIsAwake = true
var petDogIsPresent = false

func CanFastAttack(knightIsAwake bool) bool {
	// solo puede atacar si el caballero esta dormido
	if !knightIsAwake {
		return true
	}
	return false
}
func CanSpy(knightIsAwake, archerIsAwake, prisonerIsAwake bool) bool {
	// solo se puede espiar si hay alguno despierto, de lo contrario es un desperdicio de tiempo
	if knightIsAwake || archerIsAwake || prisonerIsAwake {
		return true
	}
	return false
}
func CanSignalPrisoner(archerIsAwake, prisonerIsAwake bool) bool {
	// el arquero debe estar dormido para poder enviale un mensaje como sonido de ave
	if !archerIsAwake && prisonerIsAwake {
		return true
	}
	return false
}
func CanFreePrisoner(knightIsAwake, archerIsAwake, prisonerIsAwake, petDogIsPresent bool) bool {
	if petDogIsPresent {
		if !archerIsAwake {
			return true
		}
	} else if !petDogIsPresent {
		if prisonerIsAwake && !knightIsAwake && !archerIsAwake {
			return true
		}
	}
	return false
}
func main() {
	if CanFastAttack(knightIsAwake) {
		fmt.Println("Se puede realizar un ataque rapido.")
	} else {
		fmt.Println("No Se puede realizar un ataque rapido.")
	}

	if CanSpy(knightIsAwake, archerIsAwake, PrisonerIsAwake) {
		fmt.Println("Se puede espiar.")
	} else {
		fmt.Println("No se puede espiar.")
	}

	if CanSignalPrisoner(archerIsAwake, PrisonerIsAwake) {
		fmt.Println("Se puede enviar un mensaje al prisionero.")
	} else {
		fmt.Println("No se puede enviar un mensaje al prisionero.")
	}

	if CanFreePrisoner(knightIsAwake, archerIsAwake, PrisonerIsAwake, petDogIsPresent) {
		fmt.Println("Se puede liberar al prisionero.")
	} else {
		fmt.Println("No se puede liberar al prisionero.")
	}
}
