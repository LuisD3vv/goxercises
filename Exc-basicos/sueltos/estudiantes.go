package main

import "fmt"

type Presentarse interface {
	calcularImc() float32
}

func Print(p Presentarse) {
	p.calcularImc()
}

type Persona struct {
	Nombre   string
	Apellido string
	Edad     int
	Estatura float32
	Peso     float32
}

type Alien struct {
	Nombre   string
	Apellido string
	Edad     int
	Estatura float32
	Peso     float32
}

func (p Persona) calcularImc() float32 {
	return p.Peso / (p.Estatura * p.Estatura)
}

func (a Alien) calcularImc() float32 {
	return a.Peso / (a.Estatura * a.Estatura)
}
//func main() {
	yo := Persona{
		Nombre:   "Luis",
		Apellido: "Aguilar",
		Edad:     21,
		Estatura: 1.95,
		Peso:     95,
	}
	yoAlien := Alien{
		Nombre:   "Siul",
		Apellido: "raliugA",
		Edad:     21,
		Estatura: 1.50,
		Peso:     45,
	}
	resultado := yo.calcularImc()
	resultado2 := yoAlien.calcularImc()

	if resultado < 18.5 {
		fmt.Println("Bajo Peso", yo.Nombre)
	} else if resultado > 18.5 && resultado < 24.9 {
		fmt.Println("Peso saludable", yo.Nombre)
	} else if resultado > 24.9 && resultado < 29.9 {
		fmt.Println("Sobrepeso", yo.Nombre)
	} else {
		fmt.Println("Obesidad cerdo de mierda", yo.Nombre)
	}

	if resultado2 < 18.5 {
		fmt.Println("Bajo Peso", yoAlien.Nombre)
	} else if resultado2 > 18.5 && resultado2 < 24.9 {
		fmt.Println("Peso saludable", yoAlien.Nombre)
	} else if resultado2 > 24.9 && resultado2 < 29.9 {
		fmt.Println("Sobrepeso", yoAlien.Nombre)
	} else {
		fmt.Println("Obesidad cerdo de mierda", yoAlien.Nombre)
	}
}
