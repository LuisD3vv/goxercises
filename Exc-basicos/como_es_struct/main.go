package main

import "fmt"

type User struct {
	Name     string
	Lastname string
	Age      int
}

// esta recibiendo una variable de tipo de dato User, que  siendo un puntero podemos trabajar con sus datos y modificarlos
func aumentarEdad(s *User) {
	s.Age += 1
}

func sheet() {
	user1 := User{
		Name:     "Luis",
		Lastname: "Aguilar",
		Age:      21,
	}
	fmt.Println(user1)
	aumentarEdad(&user1)
	fmt.Println(user1)

}

// aqui la funcion ya recibe un puntero del slice que apunta a la primera direccion
func aumentarEdades(user []User) {
	// i es el indice, no el objeto del slice.
	for i := range user {
		// user[i].Age++ forma correcta sin puntero
		// (*user) slice
		//(*user)[i] user
		//(*user)[i].Age++ campo real del user
		user[i].Age++ // forma correcta de acceder a las propiedades
	}
}

func main() {
	// creando y declarando el putisimo slice
	users := []User{
		{Name: "Luis", Lastname: "Aguilar", Age: 21},
		{Name: "Eduardo", Lastname: "Aguilar", Age: 24},
		{Name: "William", Lastname: "Herdez", Age: 21},
	}

	aumentarEdades(users)

	fmt.Println(users)
}

/*
Solo se necesita para un slice como referencia
cuando se quiere modificar el slice en si,
no su contenido, como por ejemplo cambiar la longitud
y reemplazar el slice completo

*/
