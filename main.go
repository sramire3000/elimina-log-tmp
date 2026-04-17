package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d Bytes", bytes)
	}
}

func tieneExtensionTemporal(nombre string, extensiones []string) bool {
	extension := filepath.Ext(nombre)
	for _, ext := range extensiones {
		if strings.EqualFold(extension, ext) {
			return true
		}
	}
	return false
}

func directorioExiste(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func normalizarDirectorios(candidatos []string) []string {
	unicos := make([]string, 0, len(candidatos))
	vistos := make(map[string]struct{}, len(candidatos))
	for _, dir := range candidatos {
		if dir == "" {
			continue
		}
		limpio := filepath.Clean(dir)
		if _, yaExiste := vistos[limpio]; yaExiste {
			continue
		}
		if !directorioExiste(limpio) {
			continue
		}
		vistos[limpio] = struct{}{}
		unicos = append(unicos, limpio)
	}
	return unicos
}

func directoriosTemporalesSistema() []string {
	candidatos := []string{os.TempDir()}

	switch runtime.GOOS {
	case "windows":
		if temp := os.Getenv("TEMP"); temp != "" {
			candidatos = append(candidatos, temp)
		}
		if tmp := os.Getenv("TMP"); tmp != "" {
			candidatos = append(candidatos, tmp)
		}
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			candidatos = append(candidatos, filepath.Join(localAppData, "Temp"))
		}
		if windir := os.Getenv("WINDIR"); windir != "" {
			candidatos = append(candidatos, filepath.Join(windir, "Temp"))
		}
	default:
		candidatos = append(candidatos, "/tmp", "/var/tmp")
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			candidatos = append(candidatos, filepath.Join(home, ".cache"))
		}
	}

	return normalizarDirectorios(candidatos)
}

func directoriosTemporalesPorNavegador() map[string][]string {
	home, _ := os.UserHomeDir()
	porNavegador := map[string][]string{
		"edge":    {},
		"chrome":  {},
		"firefox": {},
		"brave":   {},
		"vivaldi": {},
	}

	switch runtime.GOOS {
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			return porNavegador
		}

		edgeBase := filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default")
		chromeBase := filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default")
		braveBase := filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default")
		vivaldiBase := filepath.Join(localAppData, "Vivaldi", "User Data", "Default")
		firefoxProfiles := filepath.Join(localAppData, "Mozilla", "Firefox", "Profiles")

		porNavegador["edge"] = append(porNavegador["edge"],
			filepath.Join(edgeBase, "Cache"),
			filepath.Join(edgeBase, "Code Cache"),
			filepath.Join(edgeBase, "GPUCache"),
			filepath.Join(edgeBase, "Service Worker", "CacheStorage"),
			filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Crashpad", "reports"),
		)

		porNavegador["chrome"] = append(porNavegador["chrome"],
			filepath.Join(chromeBase, "Cache"),
			filepath.Join(chromeBase, "Code Cache"),
			filepath.Join(chromeBase, "GPUCache"),
			filepath.Join(chromeBase, "Service Worker", "CacheStorage"),
			filepath.Join(localAppData, "Google", "Chrome", "User Data", "Crashpad", "reports"),
		)

		porNavegador["brave"] = append(porNavegador["brave"],
			filepath.Join(braveBase, "Cache"),
			filepath.Join(braveBase, "Code Cache"),
			filepath.Join(braveBase, "GPUCache"),
			filepath.Join(braveBase, "Service Worker", "CacheStorage"),
			filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Crashpad", "reports"),
		)

		porNavegador["vivaldi"] = append(porNavegador["vivaldi"],
			filepath.Join(vivaldiBase, "Cache"),
			filepath.Join(vivaldiBase, "Code Cache"),
			filepath.Join(vivaldiBase, "GPUCache"),
			filepath.Join(vivaldiBase, "Service Worker", "CacheStorage"),
			filepath.Join(localAppData, "Vivaldi", "User Data", "Crashpad", "reports"),
		)

		porNavegador["firefox"] = append(porNavegador["firefox"],
			firefoxProfiles,
		)
	default:
		if home == "" {
			return porNavegador
		}

		porNavegador["chrome"] = append(porNavegador["chrome"],
			filepath.Join(home, ".cache", "google-chrome"),
			filepath.Join(home, ".config", "google-chrome", "Default", "Service Worker", "CacheStorage"),
		)

		porNavegador["edge"] = append(porNavegador["edge"],
			filepath.Join(home, ".cache", "microsoft-edge"),
			filepath.Join(home, ".config", "microsoft-edge", "Default", "Service Worker", "CacheStorage"),
		)

		porNavegador["brave"] = append(porNavegador["brave"],
			filepath.Join(home, ".cache", "BraveSoftware", "Brave-Browser"),
			filepath.Join(home, ".config", "BraveSoftware", "Brave-Browser", "Default", "Service Worker", "CacheStorage"),
		)

		porNavegador["vivaldi"] = append(porNavegador["vivaldi"],
			filepath.Join(home, ".cache", "vivaldi"),
			filepath.Join(home, ".config", "vivaldi", "Default", "Service Worker", "CacheStorage"),
		)

		porNavegador["firefox"] = append(porNavegador["firefox"],
			filepath.Join(home, ".cache", "mozilla", "firefox"),
			filepath.Join(home, ".mozilla", "firefox"),
		)
	}

	for navegador, dirs := range porNavegador {
		porNavegador[navegador] = normalizarDirectorios(dirs)
	}

	return porNavegador
}

func directoriosTemporalesNavegadoresSeleccionados(seleccionados []string) []string {
	porNavegador := directoriosTemporalesPorNavegador()
	candidatos := []string{}

	for _, navegador := range seleccionados {
		clave := strings.ToLower(strings.TrimSpace(navegador))
		dirs, ok := porNavegador[clave]
		if !ok {
			continue
		}
		candidatos = append(candidatos, dirs...)
	}

	return normalizarDirectorios(candidatos)
}

func leerSeleccionNavegadores(reader *bufio.Reader) []string {
	opciones := map[string]string{
		"1": "todos",
		"2": "edge",
		"3": "chrome",
		"4": "brave",
		"5": "firefox",
		"6": "vivaldi",
	}

	fmt.Println("\nSelecciona navegadores para limpiar:")
	fmt.Println("1. Todos")
	fmt.Println("2. Edge")
	fmt.Println("3. Chrome")
	fmt.Println("4. Brave")
	fmt.Println("5. Firefox")
	fmt.Println("6. Vivaldi")
	fmt.Print("Ingresa una o varias opciones separadas por coma (ej: 2,4): ")

	entrada, _ := reader.ReadString('\n')
	entrada = strings.TrimSpace(entrada)
	if entrada == "" {
		return []string{"edge", "chrome", "brave", "firefox", "vivaldi"}
	}

	seleccionados := []string{}
	vistos := map[string]struct{}{}

	for _, parte := range strings.Split(entrada, ",") {
		parte = strings.TrimSpace(parte)
		nombre, ok := opciones[parte]
		if !ok {
			continue
		}
		if nombre == "todos" {
			return []string{"edge", "chrome", "brave", "firefox", "vivaldi"}
		}
		if _, existe := vistos[nombre]; existe {
			continue
		}
		vistos[nombre] = struct{}{}
		seleccionados = append(seleccionados, nombre)
	}

	if len(seleccionados) == 0 {
		return []string{"edge", "chrome", "brave", "firefox", "vivaldi"}
	}

	return seleccionados
}

func esArchivoTemporalNavegador(path string, nombre string) bool {
	lowerPath := strings.ToLower(path)
	lowerName := strings.ToLower(nombre)

	protegidos := map[string]struct{}{
		"cookies":         {},
		"cookies-journal": {},
		"history":         {},
		"history-journal": {},
		"login data":      {},
		"web data":        {},
		"bookmarks":       {},
		"preferences":     {},
		"places.sqlite":   {},
		"favicons.sqlite": {},
	}
	if _, esProtegido := protegidos[lowerName]; esProtegido {
		return false
	}

	keywordsRuta := []string{
		"cache", "code cache", "gpucache", "shadercache", "service worker", "crashpad", "minidumps", "startupcache", "cache2", "tmp", "temp",
	}
	for _, kw := range keywordsRuta {
		if strings.Contains(lowerPath, kw) {
			return true
		}
	}

	keywordsNombre := []string{"tmp", "temp", "cache", "crash"}
	for _, kw := range keywordsNombre {
		if strings.Contains(lowerName, kw) {
			return true
		}
	}

	return false
}

// BuscarArchivos busca archivos con extensiones dadas y guarda resultados
func BuscarArchivos(root string, extensiones []string, guardar bool, antiguedadMinima time.Duration, incluirTemporalesNavegador bool) ([]string, error) {
	var encontrados []string
	var salida []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			salida = append(salida, fmt.Sprintf("Error accediendo a %s: %v", path, err))
			return nil
		}

		if info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}

		if antiguedadMinima > 0 && time.Since(info.ModTime()) < antiguedadMinima {
			return nil
		}

		if tieneExtensionTemporal(info.Name(), extensiones) || (incluirTemporalesNavegador && esArchivoTemporalNavegador(path, info.Name())) {
			linea := fmt.Sprintf("Archivo: %s | Tamaño: %s | Modificado: %s", path, formatoTamaño(info.Size()), info.ModTime().Format("2006-01-02 15:04:05"))
			fmt.Println(linea)
			salida = append(salida, linea)
			encontrados = append(encontrados, path)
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
		_ = os.Chmod(archivo, 0o666)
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

func buscarEnDirectorios(directorios []string, extensiones []string, antiguedadMinima time.Duration, incluirTemporalesNavegador bool) []string {
	var encontrados []string
	for _, dir := range directorios {
		fmt.Printf("\n🔎 Escaneando: %s\n", dir)
		archivos, err := BuscarArchivos(dir, extensiones, false, antiguedadMinima, incluirTemporalesNavegador)
		if err != nil {
			fmt.Printf("Error escaneando %s: %v\n", dir, err)
			continue
		}
		encontrados = append(encontrados, archivos...)
	}
	return encontrados
}

// MostrarMenu imprime el menú y gestiona la entrada
func MostrarMenu() {
	reader := bufio.NewReader(os.Stdin)
	extensiones := []string{".tmp", ".log", ".temp", ".dmp", ".part", ".crdownload"}
	antiguedadMinima := 24 * time.Hour

	for {
		fmt.Println("\n📂 Menú de limpieza de temporales")
		fmt.Println("1. Buscar archivos")
		fmt.Println("2. Eliminar archivos")
		fmt.Println("3. Limpiar temporales del sistema (Linux/Windows)")
		fmt.Println("4. Salir")
		fmt.Print("Selecciona una opción: ")

		opcion, _ := reader.ReadString('\n')
		opcion = strings.TrimSpace(opcion)

		switch opcion {
		case "1":
			fmt.Print("Ingresa el directorio a escanear: ")
			dir, _ := reader.ReadString('\n')
			dir = strings.TrimSpace(dir)

			fmt.Printf("Solo se listarán archivos con más de %d horas de antigüedad.\n", int(antiguedadMinima.Hours()))
			_, err := BuscarArchivos(dir, extensiones, true, antiguedadMinima, false)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "2":
			fmt.Print("Ingresa el directorio para eliminar archivos: ")
			dir, _ := reader.ReadString('\n')
			dir = strings.TrimSpace(dir)

			fmt.Printf("Solo se eliminarán archivos con más de %d horas de antigüedad.\n", int(antiguedadMinima.Hours()))
			archivos, err := BuscarArchivos(dir, extensiones, true, antiguedadMinima, false)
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
			dirsSistema := directoriosTemporalesSistema()
			navegadores := leerSeleccionNavegadores(reader)
			dirsNavegadores := directoriosTemporalesNavegadoresSeleccionados(navegadores)
			dirs := append(dirsSistema, dirsNavegadores...)
			dirs = normalizarDirectorios(dirs)
			if len(dirs) == 0 {
				fmt.Println("No se encontraron directorios temporales válidos en este sistema.")
				break
			}

			fmt.Printf("\nNavegadores seleccionados: %s\n", strings.Join(navegadores, ", "))
			fmt.Println("Directorios temporales detectados (sistema + navegadores elegidos):")
			for _, dir := range dirs {
				fmt.Printf("- %s\n", dir)
			}

			fmt.Printf("\nSe buscarán archivos temporales de más de %d horas de antigüedad.\n", int(antiguedadMinima.Hours()))
			fmt.Println("Recomendación: cierra Edge, Chrome, Brave, Firefox y Vivaldi para mejorar la limpieza.")
			archivos := buscarEnDirectorios(dirs, extensiones, antiguedadMinima, true)
			if len(archivos) == 0 {
				fmt.Println("No se encontraron archivos temporales para eliminar.")
				break
			}

			fmt.Printf("\nSe encontraron %d archivos temporales. ¿Deseas eliminarlos? (s/n): ", len(archivos))
			confirmar, _ := reader.ReadString('\n')
			confirmar = strings.TrimSpace(confirmar)

			if strings.EqualFold(confirmar, "s") {
				EliminarArchivos(archivos)
			} else {
				fmt.Println("Operación cancelada.")
			}
		case "4":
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
