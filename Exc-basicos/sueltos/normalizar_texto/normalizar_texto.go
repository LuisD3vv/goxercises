package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// un string no puede ser nil, un valor no establecido y un valor que fue estavblecido como vacio

func validarString(cadena string) error {
	if strings.TrimSpace(cadena) == "" {
		return fmt.Errorf("Cadena vacia")
	}
	// logica para guardar
	return nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ingresa una cadena: ")
	nombre, _ := reader.ReadString('\n') // solitica un caracter delimitador
	minusculas := strings.ToLower(nombre)

	contar := strings.Count(minusculas, "a")
	fmt.Println("Cantidad de apariciones de a", contar)

	index := strings.Index(nombre, "l")
	fmt.Printf("indice de donde esta la letra l aqui: %d: ", index)

	remplazar := strings.Replace(minusculas, "luis", "luision", len(minusculas))

	if validarString(nombre) == nil {
		fmt.Println("cadena sin errores")
	}

	fmt.Print("Se remplazo 'luis' con 'luison': ", remplazar)
	fmt.Printf("el texto se transformo a minusculas de %s a %s: ", nombre, minusculas)

}
