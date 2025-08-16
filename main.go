package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// formatoTamaño convierte bytes a una cadena legible
func formatoTamaño(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	default:
		return fmt.Sprintf("%d Bytes", bytes)
	}
}

// BuscarArchivos busca archivos con extensiones dadas y guarda resultados
func BuscarArchivos(root string, extensiones []string, guardar bool) ([]string, error) {
	var encontrados []string
	var salida []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			salida = append(salida, fmt.Sprintf("Error accediendo a %s: %v", path, err))
			return nil
		}
		if !info.IsDir() {
			for _, ext := range extensiones {
				if strings.HasSuffix(info.Name(), ext) {
					linea := fmt.Sprintf("Archivo: %s | Tamaño: %s", path, formatoTamaño(info.Size()))
					fmt.Println(linea)
					salida = append(salida, linea)
					encontrados = append(encontrados, path)
					break
				}
			}
		}
		return nil
	})

	if guardar {
		guardarResultados(salida)
	}

	return encontrados, err
}

// guardarResultados escribe los resultados en un archivo
func guardarResultados(lineas []string) {
	archivo, err := os.OpenFile("resultados.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("❌ Error creando archivo de resultados: %v\n", err)
		return
	}
	defer archivo.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	archivo.WriteString("=== Resultados (" + timestamp + ") ===\n")
	for _, linea := range lineas {
		archivo.WriteString(linea + "\n")
	}
	archivo.WriteString("\n")
	fmt.Println("📁 Resultados guardados en 'resultados.txt'")
}

// EliminarArchivos elimina los archivos dados y guarda log
func EliminarArchivos(archivos []string) {
	var salida []string
	for _, archivo := range archivos {
		err := os.Remove(archivo)
		if err != nil {
			linea := fmt.Sprintf("❌ Error eliminando %s: %v", archivo, err)
			fmt.Println(linea)
			salida = append(salida, linea)
		} else {
			linea := fmt.Sprintf("✅ Eliminado: %s", archivo)
			fmt.Println(linea)
			salida = append(salida, linea)
		}
	}
	guardarResultados(salida)
}

// MostrarMenu imprime el menú y gestiona la entrada
func MostrarMenu() {
	reader := bufio.NewReader(os.Stdin)
	extensiones := []string{".tmp", ".log"}

	for {
		fmt.Println("\n📂 Menú de Archivos .tmp y .log")
		fmt.Println("1. Buscar archivos")
		fmt.Println("2. Eliminar archivos")
		fmt.Println("3. Salir")
		fmt.Print("Selecciona una opción: ")

		opcion, _ := reader.ReadString('\n')
		opcion = strings.TrimSpace(opcion)

		switch opcion {
		case "1":
			fmt.Print("Ingresa el directorio a escanear: ")
			dir, _ := reader.ReadString('\n')
			dir = strings.TrimSpace(dir)

			_, err := BuscarArchivos(dir, extensiones, true)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "2":
			fmt.Print("Ingresa el directorio para eliminar archivos: ")
			dir, _ := reader.ReadString('\n')
			dir = strings.TrimSpace(dir)

			archivos, err := BuscarArchivos(dir, extensiones, true)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				break
			}
			if len(archivos) == 0 {
				fmt.Println("No se encontraron archivos .tmp o .log.")
				break
			}

			fmt.Print("¿Estás seguro de que deseas eliminar estos archivos? (s/n): ")
			confirmar, _ := reader.ReadString('\n')
			confirmar = strings.TrimSpace(confirmar)

			if confirmar == "s" || confirmar == "S" {
				EliminarArchivos(archivos)
			} else {
				fmt.Println("Operación cancelada.")
			}
		case "3":
			fmt.Println("👋 Saliendo del programa.")
			return
		default:
			fmt.Println("Opción inválida. Intenta de nuevo.")
		}
	}
}

func main() {
	MostrarMenu()
}
