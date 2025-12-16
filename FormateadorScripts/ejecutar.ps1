# Script PowerShell para ejecutar el formateador de archivos SQL
# Uso: 1. Edita las variables de configuración abajo
#      2. Abre PowerShell en esta carpeta
#      3. Ejecuta: .\ejecutar.ps1
#      4. Si no funciona, ejecuta primero: Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser

# ====================================
# CONFIGURACIÓN
# ====================================

# Directorio donde están los archivos SQL (OBLIGATORIO)
# Ejemplo: C:\MisScripts o C:\Database\Scripts
$DIRECTORIO = ""

# Tipo de archivo (por defecto: sql)
$TIPO_ARCHIVO = "sql"

# Tipo de retorno de carro (LF o CRLF, por defecto: LF)
$TIPO_RETORNO = "LF"

# ====================================
# FIN DE CONFIGURACIÓN
# ====================================

Clear-Host

Write-Host ""
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "FORMATEADOR DE ARCHIVOS SQL" -ForegroundColor Cyan
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""

# Validar que el directorio está configurado
if ([string]::IsNullOrEmpty($DIRECTORIO)) {
    Write-Host "ERROR: No has configurado el DIRECTORIO" -ForegroundColor Red
    Write-Host ""
    Write-Host "Edita este archivo y establece la variable DIRECTORIO" -ForegroundColor Yellow
    Write-Host "Ejemplo: `$DIRECTORIO = 'C:\MisScripts'" -ForegroundColor Yellow
    Write-Host ""
    Read-Host "Presiona Enter para salir"
    exit 1
}

# Validar que el directorio existe
if (!(Test-Path $DIRECTORIO)) {
    Write-Host "ERROR: El directorio no existe: $DIRECTORIO" -ForegroundColor Red
    Write-Host ""
    Write-Host "Verifica que la ruta es correcta." -ForegroundColor Yellow
    Write-Host ""
    Read-Host "Presiona Enter para salir"
    exit 1
}

# Mostrar configuración
Write-Host "Configuración:" -ForegroundColor Green
Write-Host "  Directorio: $DIRECTORIO"
Write-Host "  Tipo de archivo: *.$TIPO_ARCHIVO"
Write-Host "  Tipo de retorno: $TIPO_RETORNO"
Write-Host ""

# Ejecutar el formateador
Write-Host "Iniciando el formateador..." -ForegroundColor Green
Write-Host ""

& ".\formatadorscripts.exe" -dir $DIRECTORIO -type $TIPO_ARCHIVO -ending $TIPO_RETORNO

Write-Host ""
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "Proceso completado" -ForegroundColor Cyan
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""
Read-Host "Presiona Enter para salir"
