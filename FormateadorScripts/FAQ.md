# Preguntas Frecuentes (FAQ)

## Uso General

### P: ¿Cómo ejecuto el programa?
R: Abre PowerShell o CMD, navega a la carpeta donde está `formatadorscripts.exe` y ejecuta:
```powershell
.\formatadorscripts.exe -dir C:\Ruta\A\Directorio
```

### P: ¿Qué parámetros puedo usar?
R: Parámetros obligatorios:
- `-dir`: Directorio donde buscar archivos

Parámetros opcionales:
- `-type`: Tipo de archivo (defecto: sql)
- `-ending`: Tipo de retorno de carro LF o CRLF (defecto: LF)
- `-help`: Mostrar ayuda

### P: ¿El programa modifica mis archivos inmediatamente?
R: No, primero escanea y muestra un listado, luego pregunta si desea proceder. Solo modifica si responde "s" o "si".

### P: ¿Puedo recuperar los archivos originales si algo falla?
R: Sí, el programa crea automáticamente una carpeta de backup con todos los archivos originales antes de modificar.

## Encoding

### P: ¿Qué encodings soporta?
R: El programa detecta:
- UTF-8 (válido)
- Latin-1 / ISO-8859-1 (inválido)
- Cualquier otro encoding no-UTF-8

Y convierte todos a UTF-8.

### P: ¿Por qué convertir a UTF-8?
R: UTF-8 es el estándar internacional para:
- Compatibilidad con bases de datos modernas
- Soporte para caracteres especiales
- Mejor portabilidad entre sistemas

### P: ¿Qué pasa con caracteres especiales durante la conversión?
R: La conversión respeta los caracteres especiales. Por ejemplo, 'ñ', 'é', etc. se mantienen correctamente.

### P: ¿Puedo convertir UTF-8 a otro encoding?
R: Actualmente no. El programa solo convierte a UTF-8. Es la opción más compatible.

## Retorno de Carro

### P: ¿Cuál es la diferencia entre LF y CRLF?
R: 
- **LF** (Line Feed, `\n`): Usado en Unix/Linux/macOS
- **CRLF** (Carriage Return + Line Feed, `\r\n`): Usado en Windows

El programa por defecto usa LF (Unix) que es más compatible.

### P: ¿Por qué LF por defecto?
R: 
- Es el estándar en bases de datos (SQL Server, PostgreSQL, MySQL)
- Git funciona mejor con LF
- Es más pequeño (menos bytes)

### P: ¿Puedo usar CRLF en lugar de LF?
R: Sí, usa el parámetro `-ending CRLF`:
```powershell
.\formatadorscripts.exe -dir C:\Scripts -ending CRLF
```

## Carpeta de Backup

### P: ¿Dónde se guarda la carpeta de backup?
R: En el mismo directorio que los archivos originales, con nombre `backup_YYYYMMDD_HHMMSS`

Ejemplo: `backup_20251216_143052`

### P: ¿Puedo usar los archivos del backup?
R: Sí, son copias exactas de los originales. Puedes copiarlos de vuelta si necesitas.

### P: ¿Puedo eliminar la carpeta de backup?
R: Sí, una vez que confirms que los cambios son correctos, puedes eliminarla. Pero es recomendable mantenerla por un tiempo.

### P: ¿Se crean múltiples backups?
R: Sí, cada ejecución crea un nuevo backup con timestamp diferente, evitando sobreescrituras.

## Reporte

### P: ¿Dónde está el reporte?
R: Se llama `REPORTE_CAMBIOS.md` y está en el mismo directorio que los archivos originales.

### P: ¿Qué información contiene el reporte?
R: 
- Fecha y hora de ejecución
- Directorio procesado
- Número de archivos analizados
- Número de archivos modificados
- Lista detallada de cambios por archivo
- Carpeta de backup
- Configuración utilizada

### P: ¿Puedo compartir el reporte?
R: Sí, es un archivo Markdown que se puede abrir en cualquier editor o en un navegador web.

## Problemas y Soluciones

### P: El programa dice "El parámetro -dir es obligatorio"
R: Debes especificar el directorio:
```powershell
.\formatadorscripts.exe -dir C:\Ruta\Correcta
```

### P: "Error: El directorio no existe"
R: Verifica que el path es correcto y que el directorio existe.

Prueba esto para ver los directorios:
```powershell
ls C:\Ruta
dir C:\Ruta
```

### P: "No se encontraron archivos *.sql"
R: 
- El directorio existe pero no contiene archivos .sql
- O están en subcarpetas (el programa solo ve la raíz)
- Verifica que tienen extensión .sql (minúscula)

### P: El programa dice "Error al procesar ficheros"
R: Posibles causas:
- Permisos insuficientes en el directorio
- Archivos abiertos en otro programa
- Espacio insuficiente en disco
- Antivirus bloqueando la operación

Soluciones:
- Ejecuta como Administrador si es necesario
- Cierra archivos abiertos
- Verifica espacio en disco
- Añade excepciones en el antivirus

### P: El programa se queda esperando entrada
R: El programa pregunta "¿Desea proceder a actualizar los archivos? (s/n):"
Escribe "s" o "si" y presiona Enter para continuar, o "n" para cancelar.

## Archivo de Prueba

### P: ¿Dónde obtengo archivos de prueba?
R: El proyecto incluye `ejemplo1.sql` y `ejemplo2.sql` que puedes usar.

O crea tus propios archivos:
1. Abre Notepad o un editor
2. Copia contenido SQL
3. Guarda con diferente encoding:
   - En Notepad: File > Save As > Encoding
   - En VS Code: Click derecha > "Change File Encoding"

### P: ¿Cómo creo un archivo con encoding Latin-1?
R: En VS Code:
1. Abre o crea un archivo .sql
2. Click en la esquina inferior derecha donde dice "UTF-8"
3. Selecciona "Latin 1" o similar
4. Guarda el archivo

En Notepad:
1. File > Save As
2. Selecciona "ANSI" en Encoding
3. Guarda

## Rendimiento

### P: ¿Cuánto tiempo tarda en procesar?
R: Depende del número y tamaño de los archivos:
- 10 archivos pequeños: < 1 segundo
- 100 archivos: 1-5 segundos
- 1000 archivos: 10-30 segundos

### P: ¿Puedo procesar muchos archivos a la vez?
R: Sí, el programa está optimizado para procesar cientos de archivos.

### P: ¿Hay límite de tamaño de archivo?
R: No hay límite teórico, pero archivos muy grandes (>100MB) pueden ser lentos.

## Distribución

### P: ¿Puedo usar el .exe en otro ordenador?
R: Sí, el .exe es independiente y no requiere Go instalado.

Solo requiere:
- Windows 7 o superior
- Permiso de lectura/escritura en los directorios

### P: ¿Es seguro el .exe?
R: Sí, es seguro. Es un ejecutable compilado desde código Go abierto.

Si el antivirus lo bloquea:
1. Adiciona una excepción en el antivirus
2. O recompila desde el código fuente

### P: ¿Cómo distribyo el programa a mis colegas?
R: Simplemente copia la carpeta `FormateadorScripts` o solo el archivo `formatadorscripts.exe`

Recomendado distribuir:
```
FormateadorScripts/
├── formatadorscripts.exe
├── README.md
└── PRUEBAS.md
```

## Desarrollo

### P: ¿Puedo modificar el código?
R: Sí, el código fuente está en `main.go` y es completamente editable.

Después de modificar:
```powershell
go build -o formatadorscripts.exe main.go
```

### P: ¿Cómo agrego nuevas características?
R: Edita `main.go` y busca dónde agregar la funcionalidad, luego recompila.

Consulta `DESARROLLO.md` para más detalles.

### P: ¿Qué lenguaje de programación se usa?
R: Go 1.21 (también llamado Golang)

---

¿Tienes otra pregunta? Consulta los archivos:
- `README.md` - Documentación de uso
- `DESARROLLO.md` - Guía para desarrolladores
- `PRUEBAS.md` - Cómo hacer pruebas
