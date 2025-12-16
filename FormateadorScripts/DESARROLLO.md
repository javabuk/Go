# Guía de Desarrollo

## Estructura del Proyecto

```
FormateadorScripts/
├── main.go                  # Código fuente principal
├── go.mod                   # Archivo de dependencias del módulo
├── go.sum                   # Hash de las dependencias
├── formatadorscripts.exe    # Ejecutable compilado
├── README.md                # Documentación de uso
├── PRUEBAS.md               # Guía de pruebas
├── DESARROLLO.md            # Este archivo
├── ejemplo1.sql             # Archivo de prueba 1
└── ejemplo2.sql             # Archivo de prueba 2
```

## Requisitos de desarrollo

- Go 1.21 o superior
- Windows (para compilar el ejecutable .exe)
- Terminal (PowerShell o CMD)

## Instalación de Go

### Windows

1. Descargar desde https://golang.org/dl/
2. Ejecutar el instalador
3. Verificar la instalación:
```powershell
go version
```

## Compilación

### Compilar el ejecutable

```powershell
cd c:\Area\Formacion\Go\FormateadorScripts
go build -o formatadorscripts.exe main.go
```

### Compilar para diferentes plataformas

```powershell
# Linux
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o formatadorscripts main.go

# macOS
$env:GOOS="darwin"; $env:GOARCH="amd64"; go build -o formatadorscripts main.go

# Windows (vuelta a lo normal)
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -o formatadorscripts.exe main.go
```

## Dependencias

El proyecto usa:
- Librería estándar de Go (fmt, os, path/filepath, io/ioutil, bufio, etc.)
- No tiene dependencias externas actualmente (uuid se importaba pero no se usa)

## Funcionalidades principales

### 1. Escaneo de archivos (`scanFiles`)
- Lee el directorio especificado
- Filtra por extensión
- Detecta encoding y line endings

### 2. Detección de propiedades (`detectFileProperties`)
- Valida UTF-8 usando `utf8.Valid()`
- Detecta CRLF vs LF
- Retorna encoding y tipo de retorno

### 3. Procesamiento (`createBackupAndProcess`)
- Crea carpeta de backup
- Copia archivos originales
- Convierte encoding a UTF-8
- Convierte line endings según configuración

### 4. Conversión de encoding (`convertToUTF8`)
- Decodifica Latin-1 a UTF-8
- Maneja caracteres ASCII
- Convierte caracteres de 8 bits

### 5. Generación de reporte (`generateReport`)
- Crea archivo Markdown
- Documenta todos los cambios
- Incluye timestamp y resumen

## Flujo de ejecución

```
main()
  ├── Procesar flags
  ├── Validar parámetros
  ├── scanFiles()
  │   └── detectFileProperties()
  ├── displayFileInfo()
  ├── askForConfirmation()
  ├── createBackupAndProcess()
  │   ├── Crear backup folder
  │   └── Procesar cada archivo
  │       ├── Hacer backup
  │       ├── convertToUTF8()
  │       └── Convertir line endings
  └── generateReport()
```

## Extensiones posibles

### 1. Soporte para más encodings
Actualmente solo detecta UTF-8 vs otros. Se puede extender para:
- UTF-16
- ASCII
- Otros encodings específicos del país

### 2. Logging detallado
Agregar un archivo de log detallado de todas las operaciones

### 3. Reversión de cambios
Opción para revertir cambios desde el backup

### 4. Procesamiento recursivo
Procesar subdirectorios automáticamente

### 5. Patrones de exclusión
Poder excluir archivos por patrón (ej: *.tmp, .bak, etc.)

### 6. Configuración desde archivo
Usar un archivo config.yaml o config.json para configuración persistente

## Pruebas unitarias

Ejemplo de cómo agregar pruebas:

```go
// detectFileProperties_test.go
package main

import (
    "testing"
)

func TestDetectFileProperties(t *testing.T) {
    // Crear archivo de prueba con UTF-8 y LF
    // Verificar que se detecta correctamente
}
```

## Variables de entorno

No se requieren variables de entorno específicas, pero Go usa:
- `GOOS` - Sistema operativo objetivo
- `GOARCH` - Arquitectura objetivo
- `GOPATH` - Ruta del workspace de Go (por defecto ~/go)

## Troubleshooting

### Error: "go: command not found"
- Go no está instalado o no está en PATH
- Solución: Instalar Go desde https://golang.org/dl/

### Error: "no such file or directory"
- El directorio especificado no existe
- Solución: Verificar que el path es correcto

### El ejecutable no inicia
- Puede ser un problema de permisos o antivirus
- Solución: Ejecutar desde PowerShell o permitir en el antivirus

## Rendimiento

- El programa es muy eficiente para directorios con cientos de archivos
- Para directorios con miles de archivos, puede tomar algunos segundos
- No hay limpieza automática de memoria, Go se encarga

## Seguridad

- El programa requiere permisos de lectura/escritura en el directorio
- Las copias de seguridad se crean antes de modificar
- No hay validación de malware en los archivos SQL

## Licencia

Este proyecto es de uso libre y puede ser modificado según sea necesario.

---

*Última actualización: Diciembre 2025*
