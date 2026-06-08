package main

import "fmt"

type Persona struct {
	Nombre string
	Edad   int
}

func main() {
	personas := []Persona{
		{Nombre: "Luis", Edad: 21},
		{Nombre: "Eduardo", Edad: 21},
		{Nombre: "William", Edad: 17},
		{Nombre: "Rodrigo", Edad: 18},
		{Nombre: "Sabina", Edad: 11},
	}
	for i := 0; i < len(personas); i++ {
		if personas[i].Edad > 18 {
			fmt.Println(personas[i].Nombre)
		} else {

			fmt.Println("menores: ", personas[i].Nombre)
		}
	}
}
