package main

import "fmt"

type Producto struct {
	Nombre   string
	Precio   float32
	Cantidad int
}

func total_inventario(s []Producto) float32 {
	var total = 0
	for i := 0; i < len(s); i++ {
		total += s[i].Cantidad * int(s[i].Precio)
	}
	return float32(total)

}

func main() {
	productos := []Producto{
		{Nombre: "vive 100", Precio: 20, Cantidad: 10},
		{Nombre: "Amper", Precio: 20, Cantidad: 1},
		{Nombre: "Cheetos", Precio: 15, Cantidad: 8},
		{Nombre: "Harina", Precio: 18, Cantidad: 9},
		{Nombre: "Pachicleta", Precio: 7, Cantidad: 10},
	}
	total := total_inventario(productos)
	fmt.Println(total)
}
