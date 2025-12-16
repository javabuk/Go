# Formateador de Archivos SQL

Aplicación de consola desarrollada en Go para verificar y corregir el encoding y tipo de retorno de carro en archivos SQL.

## Características

- ✅ Detecta automáticamente el encoding de los archivos
- ✅ Detecta el tipo de retorno de carro (LF/CRLF)
- ✅ Convierte archivos a UTF-8 si es necesario
- ✅ Convierte retornos de carro a LF (Unix) si es necesario
- ✅ Crea automaticamente una copia de seguridad de los archivos originales
- ✅ Genera un reporte detallado de los cambios realizados
- ✅ Interfaz interactiva por consola

## Parámetros

### Obligatorios

```
-dir <directorio>    Directorio donde se ubican los ficheros
```

### Opcionales

```
-type <tipo>         Tipo de fichero (defecto: sql)
-ending <tipo>       Tipo de retorno de carro: LF o CRLF (defecto: LF)
-help                Mostrar ayuda
```

## Uso

### Forma básica
```powershell
.\formatadorscripts.exe -dir C:\Ruta\A\Scripts
```

### Con parámetros personalizados
```powershell
.\formatadorscripts.exe -dir C:\Ruta\A\Scripts -type sql -ending LF
```

### Mostrar ayuda
```powershell
.\formatadorscripts.exe -help
```

## Flujo de ejecución

1. **Escaneo**: La aplicación escanea todos los archivos con la extensión especificada
2. **Análisis**: Detecta el encoding y tipo de retorno de carro de cada archivo
3. **Listado**: Muestra un informe de los archivos analizados
4. **Confirmación**: Pregunta si desea proceder con la actualización
5. **Backup**: Crea una carpeta con copia de seguridad de los archivos originales
6. **Procesamiento**: Actualiza los archivos necesarios
7. **Reporte**: Genera un archivo REPORTE_CAMBIOS.md con el resumen

## Salida esperada

El programa genera:
- **Carpeta de backup**: `backup_YYYYMMDD_HHMMSS` con copias de los archivos originales
- **Archivo de reporte**: `REPORTE_CAMBIOS.md` con resumen detallado de cambios

## Compilación

Para compilar el programa desde código fuente:

```powershell
# Windows (cmd)
go build -o formatadorscripts.exe main.go

# Windows (PowerShell)
go build -o formatadorscripts.exe main.go
```

## Requisitos

- Go 1.21 o superior

## Notas importantes

- El programa no modifica los archivos hasta que el usuario confirme
- Siempre se crea una copia de seguridad antes de modificar
- Los archivos originales se reemplazan con las versiones convertidas
- El encoding esperado es siempre UTF-8
- El retorno de carro esperado es LF por defecto (puede cambiarse con -ending)

## Ejemplos prácticos

### Ejemplo 1: Procesar archivos SQL en carpeta
```powershell
.\formatadorscripts.exe -dir E:\Database\Scripts
```

### Ejemplo 2: Procesar archivos específicos
```powershell
.\formatadorscripts.exe -dir C:\SQLScripts -type sql
```

### Ejemplo 3: Especificar CRLF como retorno de carro objetivo
```powershell
.\formatadorscripts.exe -dir C:\Scripts -ending CRLF
```

## Solución de problemas

**P: ¿Qué pasa si hay un error durante el procesamiento?**  
R: La carpeta de backup contiene las copias originales, permitiendo recuperar los archivos.

**P: ¿Se puede ejecutar sin confirmación?**  
R: Actualmente no, la aplicación siempre solicita confirmación antes de modificar.

**P: ¿Qué encoding detecta la aplicación?**  
R: Principalmente detecta UTF-8 vs otros (Latin-1 por ejemplo). Se convierte cualquier no-UTF-8 a UTF-8.

---

*Desarrollado con Go - 2025*
