# Sintaxis basica go

```go
package main
import "fmt"

func main() {
    // Lista de usuarios
    usuarios := []string{"Ana", "Pedro", "Juan"}
    // Mapa para llenar
    permisos := make(map[string]string)

    // Llenar basado en otra estructura
    for _, usuario := range usuarios {
        permisos[usuario] = "lectura" // Todos inician con permisos de lectura
    }
    
    // Modificar uno específico
    permisos["Admin"] = "escritura"
    fmt.Println(permisos)
}
```
