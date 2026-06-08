package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Log struct {
	Level   string // "INFO", "ERROR", "WARN"
	Message string
	Service string // "auth", "db", "api", etc
}

func CountByLevel(logs []Log) map[string]int {
	conteoL := make(map[string]int)
	// retorna el conteo de cada nivel de riesgo
	for i := range logs {
		conteoL[logs[i].Level]++
	}
	return conteoL
}

func CountByService(logs []Log) map[string]int {
	conteoS := make(map[string]int)
	// retorna el conteo de cada nivel de riesgo
	for i := range logs {
		conteoS[logs[i].Service]++
	}

	return conteoS
}

func FilterByLevel(logs []Log, level string) {
	// se filrtra por urgencia Error = urgente, earn = medio e info=bajo
	fmt.Println("----------------")
	for i := range logs {
		if level == logs[i].Level {
			fmt.Println(logs[i].Level, logs[i].Message)
		}
	}
	fmt.Println("----------------")
	return nil

}
func FilterByService(logs []Log, service string) {
	fmt.Println("----------------")
	for i := range logs {
		if service == logs[i].Service {
			fmt.Println(logs[i].Service, logs[i].Message)
		}
	}
	fmt.Println("----------------")
	return nil
}
func pedro() {

	reader := bufio.NewReader(os.Stdin)

	// Error mensaje servicio
	logs := []Log{
		{"INFO", "User login", "auth"},
		{"ERROR", "DB connection failed", "db"},
		{"WARN", "Slow response", "api"},
		{"INFO", "Token refreshed", "auth"},
		{"ERROR", "Timeout", "api"},
		{"INFO", "Query executed", "db"},
	}

	// Menu
	loop := true
	for loop {
		var opcion int
		fmt.Print("-- Analizador de logs -- \n",
			"Que deseas realizar\n",
			"1) Conteo por Nivel\n",
			"2) Conteo por Servicio\n",
			"3) Filtrar por Nivel de Urgencia\n",
			"4) Filtrar por Servicio\n",
			"5) Salir\n")

		fmt.Scanln(&opcion)

		switch opcion {
		case 1:
			result := CountByLevel(logs)
			fmt.Println(result)
			break
		case 2:
			result := CountByService(logs)
			fmt.Println(result)
			break
		case 3:
			fmt.Print("Ingresa el nivel de busqueda que deseas: ")
			nivel, _ := reader.ReadString('\n')
			nivel = strings.TrimSpace(nivel) // eliminar saltos de linea
			FilterByLevel(logs, strings.ToUpper(nivel))
			break
		case 4:
			fmt.Print("Ingresa el Servicio que deseas: ")
			srvc, _ := reader.ReadString('\n')
			srvc = strings.TrimSpace(strings.ToLower(srvc)) // eliminar saltos de linea
			FilterByService(logs, srvc)
			break
		case 5:
			fmt.Println("Hasta luego")
			loop = false
			break
		default:
			fmt.Println("Ingresa una opcion correta")
			break
		}
	}
}

/*mapo es un  tipo clave valor fundamental para almacenar datos en go, similar a python y js
edades := map[dato clave]dato valor {


	// se puede llenar mediante un bucle perro para eso debe de ser creado con make.
	{}

*/
