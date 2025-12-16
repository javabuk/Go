# Inicio Rápido

## Requisitos previos

- Windows 7 o superior
- Acceso de lectura/escritura a los directorios con archivos SQL

## Instalación

No es necesaria la instalación. Solo copia la carpeta `FormateadorScripts` donde necesites.

## Primer uso (5 minutos)

### Opción 1: Línea de comandos (Recomendado)

```powershell
# Abre PowerShell o CMD en la carpeta del programa

# Navega a la carpeta
cd C:\Ruta\A\FormateadorScripts

# Ejecuta con tu directorio
.\formatadorscripts.exe -dir C:\Ruta\A\Tus\Archivos\SQL
```

### Opción 2: Script Batch

1. Edita `ejecutar.bat`
2. Busca la línea: `set DIRECTORIO=`
3. Cambia a tu directorio: `set DIRECTORIO=C:\Ruta\A\Tus\Archivos\SQL`
4. Guarda
5. Doble click en `ejecutar.bat`

### Opción 3: Script PowerShell

1. Edita `ejecutar.ps1`
2. Busca la línea: `$DIRECTORIO = ""`
3. Cambia a tu directorio: `$DIRECTORIO = "C:\Ruta\A\Tus\Archivos\SQL"`
4. Guarda
5. Abre PowerShell y ejecuta: `.\ejecutar.ps1`

## Ejemplos de uso

### Ejemplo 1: Procesar carpeta de scripts SQL

```powershell
.\formatadorscripts.exe -dir "C:\Database\Scripts"
```

### Ejemplo 2: Procesar con retorno CRLF (Windows)

```powershell
.\formatadorscripts.exe -dir "C:\Scripts\SQL" -ending CRLF
```

### Ejemplo 3: Procesar archivos con otra extensión

```powershell
.\formatadorscripts.exe -dir "C:\Archivos" -type txt
```

## ¿Qué sucede cuando ejecuto?

1. **Escaneo**: El programa analiza todos los archivos
2. **Informe**: Muestra qué archivos necesitan cambios
3. **Confirmación**: Pregunta si desea proceder
4. **Copia**: Crea automáticamente una copia de seguridad
5. **Actualización**: Convierte los archivos
6. **Reporte**: Genera un resumen de los cambios

## Ubicación de resultados

### Carpeta de backup
```
C:\Ruta\A\Tus\Archivos\SQL\backup_20251216_143052\
```
Contiene copias de los archivos originales.

### Reporte de cambios
```
C:\Ruta\A\Tus\Archivos\SQL\REPORTE_CAMBIOS.md
```
Resumen detallado de todos los cambios.

## Preguntas frecuentes

**P: ¿Es seguro?**
R: Sí, siempre se crea backup antes de modificar.

**P: ¿Puedo deshacer los cambios?**
R: Sí, usa los archivos en la carpeta `backup_*`.

**P: ¿Qué convierte exactamente?**
R: Convierte a UTF-8 (si no lo es) y a LF (si no lo es).

**P: ¿Puedo usar CRLF en lugar de LF?**
R: Sí, usa `-ending CRLF`.

Para más preguntas, consulta [FAQ.md](FAQ.md)

## Próximos pasos

1. ✅ Copia la carpeta `FormateadorScripts`
2. ✅ Abre una terminal (PowerShell o CMD)
3. ✅ Ejecuta el programa con `-dir` de tu carpeta
4. ✅ Revisa los resultados
5. ✅ Verifica el archivo `REPORTE_CAMBIOS.md`

## Documentación completa

- **README.md** - Documentación detallada
- **FAQ.md** - Preguntas frecuentes
- **DESARROLLO.md** - Para desarrolladores
- **PRUEBAS.md** - Guía de pruebas

## Soporte

Si tienes problemas:

1. Consulta [FAQ.md](FAQ.md)
2. Verifica que tienes permiso de lectura/escritura
3. Asegúrate de que los archivos no están abiertos
4. Prueba ejecutando como Administrador

---

¡Listo para usar! Comienza con el ejemplo más simple:

```powershell
.\formatadorscripts.exe -dir "C:\Mi\Carpeta\SQL"
```

**Presiona Enter cuando esté listo para continuar...**
