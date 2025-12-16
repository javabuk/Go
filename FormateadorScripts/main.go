package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

type FileInfo struct {
	Path        string
	Encoding    string
	LineEnding  string
	NeedsUpdate bool
	UpdateType  []string
}

type AppConfig struct {
	Directory      string
	FileType       string
	LineEnding     string
	BackupFolder   string
	ReportFile     string
	Files          []FileInfo
	ModifiedFiles  []FileInfo
}

func main() {
	// Definir flags
	dirFlag := flag.String("dir", "", "Directorio donde se ubican los ficheros (obligatorio)")
	fileTypeFlag := flag.String("type", "sql", "Tipo de fichero (por defecto: sql)")
	lineEndingFlag := flag.String("ending", "LF", "Tipo de retorno de carro (por defecto: LF)")
	helpFlag := flag.Bool("help", false, "Mostrar ayuda")

	flag.Parse()

	// Mostrar ayuda
	if *helpFlag {
		showHelp()
		return
	}

	// Validar parámetros obligatorios
	if *dirFlag == "" {
		fmt.Println("❌ Error: El parámetro -dir es obligatorio")
		showHelp()
		os.Exit(1)
	}

	// Validar que el directorio existe
	if _, err := os.Stat(*dirFlag); os.IsNotExist(err) {
		fmt.Printf("❌ Error: El directorio '%s' no existe\n", *dirFlag)
		os.Exit(1)
	}

	config := &AppConfig{
		Directory:  *dirFlag,
		FileType:   *fileTypeFlag,
		LineEnding: strings.ToUpper(*lineEndingFlag),
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🔍 FORMATEADOR DE ARCHIVOS SQL")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("\n📂 Directorio: %s\n", config.Directory)
	fmt.Printf("📄 Tipo de fichero: *.%s\n", config.FileType)
	fmt.Printf("↩️  Retorno de carro esperado: %s\n\n", config.LineEnding)

	// Escanear archivos
	if err := scanFiles(config); err != nil {
		fmt.Printf("❌ Error al escanear ficheros: %v\n", err)
		os.Exit(1)
	}

	if len(config.Files) == 0 {
		fmt.Printf("⚠️  No se encontraron archivos *.%s en el directorio\n", config.FileType)
		return
	}

	// Mostrar resultados
	displayFileInfo(config)

	// Verificar si hay archivos que necesitan actualización
	needsUpdate := false
	for _, f := range config.Files {
		if f.NeedsUpdate {
			needsUpdate = true
			break
		}
	}

	if !needsUpdate {
		fmt.Println("\n✅ Todos los archivos cumplen los requisitos (UTF-8 y LF)")
		return
	}

	// Preguntar si actualizar
	if !askForConfirmation("\n¿Desea proceder a actualizar los archivos?") {
		fmt.Println("\n⏸️  Operación cancelada")
		return
	}

	// Crear carpeta de backup y procesar archivos
	if err := createBackupAndProcess(config); err != nil {
		fmt.Printf("❌ Error al procesar archivos: %v\n", err)
		os.Exit(1)
	}

	// Generar reporte
	if err := generateReport(config); err != nil {
		fmt.Printf("⚠️  Error al generar reporte: %v\n", err)
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("✅ PROCESO COMPLETADO")
	fmt.Println(strings.Repeat("=", 60))
}

func showHelp() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("FORMATEADOR DE ARCHIVOS SQL - Ayuda")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\nUso: formatadorscripts.exe -dir <directorio> [opciones]")
	fmt.Println("\nParámetros obligatorios:")
	fmt.Println("  -dir <directorio>    Directorio donde se ubican los ficheros")
	fmt.Println("\nParámetros opcionales:")
	fmt.Println("  -type <tipo>         Tipo de fichero (defecto: sql)")
	fmt.Println("  -ending <tipo>       Tipo de retorno de carro: LF o CRLF (defecto: LF)")
	fmt.Println("  -help                Mostrar esta ayuda")
	fmt.Println("\nEjemplos:")
	fmt.Println("  formatadorscripts.exe -dir C:\\Scripts")
	fmt.Println("  formatadorscripts.exe -dir C:\\Scripts -type sql -ending LF")
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

func scanFiles(config *AppConfig) error {
	files, err := ioutil.ReadDir(config.Directory)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if !strings.HasSuffix(strings.ToLower(file.Name()), "."+config.FileType) {
			continue
		}

		filePath := filepath.Join(config.Directory, file.Name())
		encoding, lineEnding, err := detectFileProperties(filePath)
		if err != nil {
			fmt.Printf("⚠️  Error al procesar %s: %v\n", file.Name(), err)
			continue
		}

		fileInfo := FileInfo{
			Path:       filePath,
			Encoding:   encoding,
			LineEnding: lineEnding,
		}

		// Determinar si necesita actualización
		var updates []string
		if encoding != "UTF-8" {
			updates = append(updates, "encoding")
		}
		if lineEnding != config.LineEnding {
			updates = append(updates, "line-ending")
		}

		if len(updates) > 0 {
			fileInfo.NeedsUpdate = true
			fileInfo.UpdateType = updates
		}

		config.Files = append(config.Files, fileInfo)
	}

	// Ordenar por nombre
	sort.Slice(config.Files, func(i, j int) bool {
		return filepath.Base(config.Files[i].Path) < filepath.Base(config.Files[j].Path)
	})

	return nil
}

func detectFileProperties(filePath string) (string, string, error) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", "", err
	}

	// Detectar encoding
	encoding := "UTF-8"
	if !utf8.Valid(content) {
		encoding = "Latin-1" // O ISO-8859-1
	}

	// Detectar tipo de retorno de carro
	lineEnding := "LF"
	if strings.Contains(string(content), "\r\n") {
		lineEnding = "CRLF"
	}

	return encoding, lineEnding, nil
}

func displayFileInfo(config *AppConfig) {
	fmt.Println("📋 ANÁLISIS DE ARCHIVOS")
	fmt.Println(strings.Repeat("-", 60))

	conforming := 0
	nonConforming := 0

	for _, file := range config.Files {
		status := "✅"
		if file.NeedsUpdate {
			status = "❌"
			nonConforming++
		} else {
			conforming++
		}

		fileName := filepath.Base(file.Path)
		fmt.Printf("%s %-40s [%s / %s]", status, fileName, file.Encoding, file.LineEnding)

		if file.NeedsUpdate {
			fmt.Printf(" ⚠️  Requiere: %s", strings.Join(file.UpdateType, ", "))
		}
		fmt.Println()
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("📊 Resumen: %d conformes, %d no conformes\n", conforming, nonConforming)
}

func askForConfirmation(prompt string) bool {
	fmt.Print(prompt + " (s/n): ")
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "s" || response == "si"
}

func createBackupAndProcess(config *AppConfig) error {
	// Crear carpeta de backup
	backupName := fmt.Sprintf("backup_%s_%d", time.Now().Format("20060102_150405"), time.Now().UnixNano()%1000)
	backupPath := filepath.Join(config.Directory, backupName)

	if err := os.MkdirAll(backupPath, 0755); err != nil {
		return fmt.Errorf("error al crear carpeta de backup: %v", err)
	}

	config.BackupFolder = backupPath
	fmt.Printf("\n💾 Creando backup en: %s\n", backupName)

	// Procesar archivos
	fmt.Println("🔄 Procesando archivos...\n")

	for _, fileInfo := range config.Files {
		if !fileInfo.NeedsUpdate {
			continue
		}

		// Hacer backup
		fileName := filepath.Base(fileInfo.Path)
		backupFile := filepath.Join(backupPath, fileName)

		content, err := ioutil.ReadFile(fileInfo.Path)
		if err != nil {
			fmt.Printf("⚠️  Error al leer %s: %v\n", fileName, err)
			continue
		}

		if err := ioutil.WriteFile(backupFile, content, 0644); err != nil {
			fmt.Printf("⚠️  Error al hacer backup de %s: %v\n", fileName, err)
			continue
		}

		// Procesar archivo
		newContent := content
		changes := []string{}

		// Convertir a UTF-8 si es necesario
		encodingOld := fileInfo.Encoding
		if encodingOld != "UTF-8" {
			newContent = convertToUTF8(newContent)
			changes = append(changes, fmt.Sprintf("encoding: %s → UTF-8", encodingOld))
		}

		// Convertir line endings si es necesario
		lineEndingOld := fileInfo.LineEnding
		if lineEndingOld != config.LineEnding {
			if config.LineEnding == "LF" {
				newContent = bytes.ReplaceAll(newContent, []byte("\r\n"), []byte("\n"))
			} else if config.LineEnding == "CRLF" {
				newContent = bytes.ReplaceAll(newContent, []byte("\r\n"), []byte("\n"))
				newContent = bytes.ReplaceAll(newContent, []byte("\n"), []byte("\r\n"))
			}
			changes = append(changes, fmt.Sprintf("line-ending: %s → %s", lineEndingOld, config.LineEnding))
		}

		// Guardar archivo actualizado
		if err := ioutil.WriteFile(fileInfo.Path, newContent, 0644); err != nil {
			fmt.Printf("❌ Error al actualizar %s: %v\n", fileName, err)
			continue
		}

		fmt.Printf("✅ %s\n", fileName)
		for _, change := range changes {
			fmt.Printf("   • %s\n", change)
		}

		fileInfo.UpdateType = changes
		config.ModifiedFiles = append(config.ModifiedFiles, fileInfo)
	}

	return nil
}

func convertToUTF8(content []byte) []byte {
	// Simple conversion for Latin-1 to UTF-8
	if utf8.Valid(content) {
		return content
	}

	// Try to decode as Latin-1 and encode as UTF-8
	var result []byte
	for _, b := range content {
		if b < 128 {
			result = append(result, b)
		} else {
			// Latin-1 byte to UTF-8
			result = append(result, 0xC2, b)
		}
	}
	return result
}

func generateReport(config *AppConfig) error {
	timestamp := time.Now().Format("02/01/2006 15:04:05")
	reportPath := filepath.Join(config.Directory, "REPORTE_CAMBIOS.md")

	content := fmt.Sprintf(`# Reporte de Cambios - Formateador de Archivos SQL

**Fecha y hora:** %s

## Resumen Ejecutivo

- **Directorio procesado:** %s
- **Tipo de fichero:** *.%s
- **Archivos analizados:** %d
- **Archivos modificados:** %d
- **Carpeta de backup:** %s

## Encoding Objetivo
- UTF-8

## Retorno de Carro Objetivo
- %s (Unix/Linux)

## Archivos Modificados

`, timestamp, config.Directory, config.FileType, len(config.Files), len(config.ModifiedFiles), filepath.Base(config.BackupFolder), config.LineEnding)

	if len(config.ModifiedFiles) == 0 {
		content += "\n*No se realizaron cambios*\n"
	} else {
		for _, file := range config.ModifiedFiles {
			fileName := filepath.Base(file.Path)
			content += fmt.Sprintf("\n### %s\n", fileName)
			content += "Cambios realizados:\n"
			for _, change := range file.UpdateType {
				content += fmt.Sprintf("- %s\n", change)
			}
		}
	}

	content += fmt.Sprintf("\n---\n*Generado automáticamente por Formateador de Archivos SQL*\n")

	if err := ioutil.WriteFile(reportPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("error al crear reporte: %v", err)
	}

	fmt.Printf("\n📄 Reporte guardado: REPORTE_CAMBIOS.md\n")
	return nil
}
