# Formateador de Archivos SQL - Proyecto Completo

## 📋 Descripción

Aplicación de consola en Go que detecta y corrige el encoding (UTF-8) y tipo de retorno de carro (LF/CRLF) en archivos SQL.

**Características principales:**
- ✅ Detección automática de encoding y line endings
- ✅ Conversión a UTF-8 y LF (o configuración personalizada)
- ✅ Copia de seguridad automática
- ✅ Interfaz interactiva
- ✅ Reporte detallado en Markdown

## 📁 Estructura del Proyecto

```
FormateadorScripts/
│
├── 📄 formatadorscripts.exe        ← Ejecutable compilado (¡ESTE ES EL PROGRAMA!)
│
├── 📚 DOCUMENTACIÓN
│   ├── README.md                   ← Documentación completa
│   ├── INICIO_RAPIDO.md           ← Guía de primeros pasos
│   ├── FAQ.md                      ← Preguntas frecuentes
│   ├── DESARROLLO.md               ← Guía para desarrolladores
│   ├── PRUEBAS.md                  ← Cómo hacer pruebas
│   └── INDICE.md                   ← Este archivo
│
├── 💻 CÓDIGO FUENTE
│   ├── main.go                     ← Código fuente completo
│   ├── go.mod                      ← Dependencias del módulo
│   └── go.sum                      ← Hashes de dependencias
│
├── 🔧 SCRIPTS DE EJECUCIÓN
│   ├── ejecutar.bat                ← Script batch para Windows
│   └── ejecutar.ps1                ← Script PowerShell
│
└── 📝 EJEMPLOS
    ├── ejemplo1.sql                ← Archivo de prueba 1
    └── ejemplo2.sql                ← Archivo de prueba 2
```

## 🚀 Inicio Rápido

### Para usuarios finales:

```powershell
# Abre PowerShell o CMD en la carpeta del programa

# Opción 1: Comando directo
.\formatadorscripts.exe -dir "C:\Ruta\A\Tus\Archivos"

# Opción 2: Usar el script batch
.\ejecutar.bat  (después de editar con tu ruta)

# Opción 3: Usar el script PowerShell
.\ejecutar.ps1  (después de editar con tu ruta)
```

Consulta [INICIO_RAPIDO.md](INICIO_RAPIDO.md) para detalles.

## 📖 Guías de Lectura

### Por rol:

**👤 Usuario final (sin experiencia técnica)**
1. [INICIO_RAPIDO.md](INICIO_RAPIDO.md) - Lee primero
2. [FAQ.md](FAQ.md) - Para preguntas
3. [README.md](README.md) - Para más detalles

**👨‍💼 Administrador de sistemas**
1. [README.md](README.md) - Overview completo
2. [DESARROLLO.md](DESARROLLO.md) - Para desplegar
3. [FAQ.md](FAQ.md) - Troubleshooting

**👨‍💻 Desarrollador**
1. [DESARROLLO.md](DESARROLLO.md) - Arquitectura
2. [main.go](main.go) - Código fuente
3. [README.md](README.md) - Especificaciones

## 💡 Casos de uso

### 1. Unificar encoding en base de datos SQL Server
```powershell
.\formatadorscripts.exe -dir "C:\SQL_Server\Scripts"
```

### 2. Preparar scripts para Git
```powershell
.\formatadorscripts.exe -dir "C:\Database" -ending LF
```

### 3. Procesar archivos con encoding Latin-1
```powershell
.\formatadorscripts.exe -dir "C:\Legacy\Scripts"
```

### 4. Cambiar de CRLF a LF
```powershell
.\formatadorscripts.exe -dir "C:\Scripts" -ending LF
```

## 📊 Funcionalidades detalladas

### Detección
- Identifica encoding actual de cada archivo
- Detecta tipo de retorno de carro (LF vs CRLF)
- Lista archivos conformes y no conformes

### Conversión
- UTF-8 compatible con cualquier caracter especial (ñ, é, etc.)
- Conversión bidireccional de line endings
- Preserva estructura y contenido de archivos

### Seguridad
- Copia automática de archivos originales
- Timestamp único para cada backup
- Posibilidad de revertir cambios fácilmente

### Reportes
- Archivo Markdown con resumen completo
- Listado detallado de cambios por archivo
- Información de timestamp y configuración

## ✨ Parámetros

### Obligatorios
```
-dir <ruta>     Directorio a procesar
```

### Opcionales
```
-type <tipo>    Extensión de archivos (defecto: sql)
-ending <tipo>  LF o CRLF (defecto: LF)
-help           Mostrar ayuda
```

## 🔧 Requisitos técnicos

### Para ejecutar
- Windows 7 o superior
- Acceso de lectura/escritura

### Para compilar (desarrollo)
- Go 1.21+
- Editor de texto o IDE (VS Code recomendado)

## 📈 Ejemplos de salida

### Escaneo
```
📋 ANÁLISIS DE ARCHIVOS
------------------------------------------------------------
❌ archivo1.sql  [UTF-8 / CRLF]    ⚠️  Requiere: line-ending
✅ archivo2.sql  [UTF-8 / LF]
------------------------------------------------------------
📊 Resumen: 1 conforme, 1 no conforme
```

### Reporte
```markdown
# Reporte de Cambios

- Archivos analizados: 2
- Archivos modificados: 1
- Carpeta de backup: backup_20251216_120000

## archivo1.sql
- line-ending: CRLF → LF
```

## 🔍 Archivos importantes

| Archivo | Propósito |
|---------|-----------|
| `formatadorscripts.exe` | ✨ Ejecutable del programa |
| `main.go` | 📝 Código fuente (Go) |
| `README.md` | 📖 Documentación completa |
| `FAQ.md` | ❓ Preguntas frecuentes |
| `INICIO_RAPIDO.md` | 🚀 Guía de primeros pasos |

## 📞 Soporte

Para problemas comunes, consulta:
1. [FAQ.md](FAQ.md) - Respuestas a preguntas frecuentes
2. [DESARROLLO.md](DESARROLLO.md) - Troubleshooting para desarrolladores
3. [README.md](README.md) - Documentación completa

## 🎯 Próximos pasos

1. ✅ Lee [INICIO_RAPIDO.md](INICIO_RAPIDO.md)
2. ✅ Prueba con `.\formatadorscripts.exe -help`
3. ✅ Ejecuta en tu directorio con archivos SQL
4. ✅ Revisa los resultados en `REPORTE_CAMBIOS.md`

## 📝 Notas de versión

**Versión 1.0 - Diciembre 2025**
- ✅ Detección de encoding (UTF-8 vs otros)
- ✅ Detección de line endings (LF vs CRLF)
- ✅ Conversión automática
- ✅ Sistema de backup
- ✅ Generación de reportes
- ✅ Interfaz interactiva
- ✅ Compilado como ejecutable .exe

## 📜 Información legal

Este software es de código abierto. Puedes:
- ✅ Usarlo libremente
- ✅ Modificar el código
- ✅ Distribuirlo
- ✅ Crear versiones personalizadas

## 🙏 Créditos

Desarrollado como herramienta profesional para normalizar encoding y line endings en scripts SQL.

---

**Última actualización:** Diciembre 2025

**Para comenzar:** Lee [INICIO_RAPIDO.md](INICIO_RAPIDO.md)

---

## Tabla de referencia rápida

### Mostrar ayuda
```powershell
.\formatadorscripts.exe -help
```

### Procesar una carpeta
```powershell
.\formatadorscripts.exe -dir "C:\MiCarpeta"
```

### Procesar con configuración personalizada
```powershell
.\formatadorscripts.exe -dir "C:\MiCarpeta" -ending CRLF
```

### Ver archivos de backup
```powershell
ls "C:\MiCarpeta\backup_*"
```

### Ver reporte de cambios
```powershell
Get-Content "C:\MiCarpeta\REPORTE_CAMBIOS.md"
```

---

¡Disfruta usando el Formateador de Archivos SQL! 🎉
