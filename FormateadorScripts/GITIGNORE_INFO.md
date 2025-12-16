# .gitignore - Control de Archivos en Git

## Descripción

El archivo `.gitignore` ha sido creado para controlar qué archivos se suben al repositorio de Git y cuáles se ignoran localmente.

## Archivos Ignorados

### Compilación y Binarios
```
*.exe          - Ejecutables compilados
*.dll          - Librerías dinámicas
*.so           - Librerías compartidas (Linux/macOS)
*.dylib        - Librerías dinámicas (macOS)
*.o            - Archivos objeto compilados
*.a            - Librerías estáticas
*.out          - Archivos compilados antiguos
```

### Archivos de Prueba
```
ejemplo1.sql   - Archivo de prueba (local)
ejemplo2.sql   - Archivo de prueba (local)
PRUEBAS.md     - Guía de pruebas (local)
test_*.sql     - Archivos de prueba generados
```

### Resultados de Ejecución
```
backup_*/      - Carpetas de backup generadas
REPORTE_CAMBIOS.md  - Reporte generado localmente
reporte_*.md   - Reportes generados localmente
*.bak          - Archivos de backup
```

### IDE y Editores
```
.vscode/       - Configuración VS Code
.idea/         - Configuración IntelliJ
*.swp          - Archivos temporales Vim
*~             - Archivos temporales
.DS_Store      - Archivos de sistema macOS
Thumbs.db      - Archivos de sistema Windows
```

### Módulos Go
```
go.mod         - Archivo de dependencias (regenerable)
go.sum         - Archivo de sumas (regenerable)
```

## Qué SÍ Se Sube al Repositorio

✅ **Código fuente:**
- main.go

✅ **Documentación:**
- README.md
- INICIO_RAPIDO.md
- FAQ.md
- DESARROLLO.md
- Todos los archivos .md de documentación

✅ **Scripts auxiliares:**
- ejecutar.bat
- ejecutar.ps1

✅ **Archivos de configuración del proyecto:**
- .gitignore

## Cómo Usar con Git

### Inicializar repositorio
```powershell
git init
git add .
git commit -m "Inicial: Formateador de Archivos SQL"
git remote add origin <tu-url-repositorio>
git push -u origin main
```

### Verificar qué se va a subir
```powershell
git status
```

### Ver qué ignora .gitignore
```powershell
git check-ignore -v <archivo>
```

## Notas Importantes

1. **go.mod y go.sum**: Se ignoran porque pueden regenerarse con `go mod tidy`
2. **Ejecutables (.exe)**: Se ignoran porque son específicos de compilación local
3. **Archivos de prueba**: Se ignoran porque son locales para testing
4. **Backups y reportes**: Se ignoran porque son generados dinámicamente
5. **Configuración IDE**: Se ignora porque es personal de cada desarrollador

## Si Necesitas Forzar un Archivo

Si por alguna razón necesitas subir un archivo que está en .gitignore:

```powershell
git add -f <archivo>
git commit -m "Forzar inclusión de <archivo>"
```

## Cambios Futuros

Si en el futuro necesitas agregar más patrones al .gitignore:

1. Abre `.gitignore`
2. Añade nuevas líneas con los patrones
3. Guarda el archivo
4. Ejecuta `git add .gitignore` y `git commit`

Ejemplos de nuevos patrones:
```
# Pruebas específicas
test_output/
*.coverage

# Builds específicos
build/
release/

# Configuración sensible
secrets.json
config.local.yaml
```

---

**Nota:** Este archivo está correctamente configurado para el proyecto Formateador de Archivos SQL y controlará adecuadamente qué se sube a Git.
