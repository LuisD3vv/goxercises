package main

import "fmt"

// regresa la aparicion de cada putisimo string
func contarPalabras(s []string) map[string]int {
	conteo := make(map[string]int)
	for i := 0; i < len(s); i++ {
		conteo[s[i]]++
	}
	return conteo
}

func main() {
	palabras := []string{"para", "comer", "todo", "todo", "hacer", "dormir"}
	fmt.Println("Conteo: ", contarPalabras(palabras))
}
