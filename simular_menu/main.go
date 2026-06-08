package main

import (
	"fmt"
	"strconv"
)

func main() {
	var op string
	var opsub string
	var n1 int
	var n2 int
	// Para salir del loop dentro de un switch anidado, necesitamos un break etiquetado
menu:
	for {
		// comando := exec.Command("clear")
		// comando.Stdout = os.Stdout
		// comando.Run()
		fmt.Printf("Selecciona una putisima opcion:\n")
		fmt.Println("1. Saludar\n2. Sumar dos numeros\n3. Submenu\n4. Salir")
		fmt.Print(">> ")
		fmt.Scanln(&op)
		op, err := strconv.Atoi(op)
		if err != nil {
			fmt.Println("error de entrada, intenta de nuevo")
			continue
		}

		switch op {
		case 1:
			fmt.Println("Hola!, Bienvenido")
		case 2:
			fmt.Println("Ingresa dos numeros (separados por un espacio): ")
			fmt.Scanln(&n1, &n2) // por defecto el separador es un espacio

			fmt.Println("La suma es: ", n1+n2)
		case 3:
			fmt.Println("Submenu: ")
		submenu: // break rompe lo mas cercano pero el label rompe lo que se decida
			for {
				fmt.Println("1. Saludar\n2. Salir submenu")
				fmt.Print(">> ")
				fmt.Scanln(&opsub)
				opsub, err := strconv.Atoi(opsub)
				if err != nil {
					fmt.Println("error de entrada, intenta de nuevo")
					continue
				}
				switch opsub {
				case 1:
					fmt.Println("Hola de nuevo!!")
				case 2:
					fmt.Println("Regresando al menu principal")
					break submenu
				}
			}
		case 4:
			break menu
		}
	}
}
