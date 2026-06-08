package main

import "fmt"

//func main() {
	var n int
	fmt.Print("Ingresa n: ")
	fmt.Scanln(&n)

	for i := 1; i < n; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("Golang")
		} else if i%3 == 0 {
			fmt.Println("Go")
		} else if i%5 == 0 {
			fmt.Println("Lang")
		} else {
			fmt.Println(i)
		}
	}
}
