# Compilación del Proyecto

## Requisitos

- Go 1.21 o superior instalado
- Windows (para compilar .exe)
- Terminal (PowerShell o CMD)

## Instalación de Go

### Windows

1. Descargar desde: https://golang.org/dl/
2. Ejecutar el instalador (.msi)
3. Seguir las instrucciones
4. Reiniciar el equipo (recomendado)

### Verificar instalación

```powershell
go version
```

Debería mostrar algo como: `go version go1.21.0 windows/amd64`

---

## Compilación

### Paso 1: Abrir terminal

```powershell
# PowerShell (recomendado)
Start-Process PowerShell -Verb RunAs

# O CMD
cmd
```

### Paso 2: Navegar a la carpeta

```powershell
cd "C:\Area\Formacion\Go\FormateadorScripts"
```

### Paso 3: Compilar

```powershell
go build -o formatadorscripts.exe main.go
```

### Resultado

Se crea `formatadorscripts.exe` de aproximadamente 2.7 MB

---

## Opciones de compilación

### Compilación estándar

```powershell
go build -o formatadorscripts.exe main.go
```

### Compilación optimizada (más pequeño)

```powershell
go build -ldflags="-s -w" -o formatadorscripts.exe main.go
```

Reduce tamaño a ~2.3 MB

### Compilación para otras plataformas

```powershell
# Linux 64-bit
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o formatadorscripts main.go

# macOS 64-bit
$env:GOOS="darwin"
$env:GOARCH="amd64"
go build -o formatadorscripts main.go

# Volver a Windows
$env:GOOS="windows"
$env:GOARCH="amd64"
go build -o formatadorscripts.exe main.go
```

---

## Modificar el código

### Ejemplo: Cambiar mensaje de bienvenida

1. Abre `main.go` en tu editor favorito
2. Busca la función `main()`
3. Modifica el texto en `fmt.Println`
4. Guarda y recompila

### Estructura de funciones

```go
main()                          // Función principal
├── showHelp()                  // Mostrar ayuda
├── scanFiles()                 // Escanear directorio
│   └── detectFileProperties()  // Detectar propiedades
├── displayFileInfo()            // Mostrar información
├── askForConfirmation()         // Preguntar confirmación
├── createBackupAndProcess()     // Hacer backup y procesar
│   └── convertToUTF8()          // Convertir a UTF-8
└── generateReport()             // Generar reporte
```

---

## Dependencias

El proyecto usa solo la librería estándar de Go:

```go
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
```

No se requieren descargas adicionales.

---

## Troubleshooting

### Error: "go: command not found"

**Solución:**
- Go no está en PATH
- Instalar Go desde https://golang.org/dl/
- Reiniciar terminal después de instalar

### Error: "no such file or directory"

**Solución:**
- Verificar que estás en la carpeta correcta
- Usar rutas absolutas

```powershell
cd "C:\Area\Formacion\Go\FormateadorScripts"
ls  # Verificar que ves main.go
```

### El ejecutable no funciona

**Solución:**
- Asegúrate de compilar desde la carpeta correcta
- Verifica que main.go está allí
- Intenta con comando completo:

```powershell
go build -o formatadorscripts.exe C:\Area\Formacion\Go\FormateadorScripts\main.go
```

---

## Desarrollo avanzado

### Agregar nuevas funciones

1. Edita `main.go`
2. Añade nueva función:

```go
func miNuevaFuncion() {
    fmt.Println("Mi función")
}
```

3. Llámala desde `main()` o desde otra función
4. Recompila:

```powershell
go build -o formatadorscripts.exe main.go
```

### Agregar pruebas unitarias

Crea archivo `main_test.go`:

```go
package main

import "testing"

func TestDetectFileProperties(t *testing.T) {
    // Tu código de prueba
}
```

Ejecuta:

```powershell
go test
```

---

## Distribución

### Opción 1: Solo el ejecutable

Distribuye solo `formatadorscripts.exe` (2.7 MB)

Ventaja: Más pequeño
Desventaja: Sin código fuente

### Opción 2: Carpeta completa

Distribuye toda la carpeta `FormateadorScripts`

Ventaja: Incluye documentación y código fuente
Desventaja: Más grande

### Opción 3: Zip comprimido

```powershell
Compress-Archive -Path "C:\Area\Formacion\Go\FormateadorScripts" -DestinationPath "FormateadorScripts.zip"
```

---

## Variables de entorno importantes

```powershell
# Mostrar GOPATH
$env:GOPATH

# Mostrar GOROOT
$env:GOROOT

# Mostrar versión de Go
go version

# Ver todas las variables
go env
```

---

## Performance

### Compilación
- Tiempo promedio: < 1 segundo
- Tamaño: ~2.7 MB (o ~2.3 MB optimizado)

### Ejecución
- Directorio con 10 archivos: < 1 segundo
- Directorio con 100 archivos: 1-5 segundos
- Directorio con 1000 archivos: 10-30 segundos

---

## Seguridad

### El ejecutable no contiene:
- Código malicioso
- Código ofuscado
- Dependencias ocultas
- Conexiones de red

### Puedes verificar:
- Inspeccionar `main.go`
- Recompilar desde código fuente
- Usar antivirus en el binario

---

## Actualización del proyecto

### Pasos recomendados

1. Realiza cambios en `main.go`
2. Prueba manualmente
3. Recompila: `go build -o formatadorscripts.exe main.go`
4. Prueba el nuevo ejecutable
5. Si es correcto, distribuye

### Versionado

Para cambiar la versión, edita esta línea en `main.go`:

```go
fmt.Println("FORMATEADOR DE ARCHIVOS SQL")  // Cambiar aquí
```

---

## Referencias útiles

- **Go Official:** https://golang.org
- **Go Docs:** https://pkg.go.dev/
- **Go Playground:** https://play.golang.org
- **Tutorial Go:** https://golang.org/doc/tutorial/getting-started

---

## Checklist de compilación

- [ ] Go 1.21+ instalado
- [ ] En carpeta correcta: `C:\Area\Formacion\Go\FormateadorScripts`
- [ ] Archivo `main.go` presente
- [ ] Terminal abierta en la carpeta
- [ ] Ejecutado: `go build -o formatadorscripts.exe main.go`
- [ ] Ejecutable creado: `formatadorscripts.exe`
- [ ] Probado: `.\formatadorscripts.exe -help`

---

## Siguiente paso

Una vez compilado exitosamente, distribuye:

```
FormateadorScripts/
├── formatadorscripts.exe    ← El programa
├── README.md                ← Documentación
├── INICIO_RAPIDO.md         ← Guía de inicio
└── FAQ.md                   ← Preguntas frecuentes
```

---

**¡Listo para compilar! 🚀**

Para comenzar, ejecuta en PowerShell:

```powershell
cd "C:\Area\Formacion\Go\FormateadorScripts"
go build -o formatadorscripts.exe main.go
.\formatadorscripts.exe -help
```
