@echo off
REM Script batch para ejecutar el formateador de archivos SQL
REM Uso: 1. Edita las variables de configuración abajo
REM       2. Ejecuta este archivo haciendo doble click
REM       3. O desde CMD: formatadorscripts.bat

setlocal enabledelayedexpansion

REM ====================================
REM CONFIGURACIÓN
REM ====================================
REM Edita las variables de abajo según tu necesidad

REM Directorio donde están los archivos SQL (OBLIGATORIO)
REM Ejemplo: C:\MisScripts o C:\Database\Scripts
set DIRECTORIO=

REM Tipo de archivo (por defecto: sql)
set TIPO_ARCHIVO=sql

REM Tipo de retorno de carro (LF o CRLF, por defecto: LF)
set TIPO_RETORNO=LF

REM ====================================
REM FIN DE CONFIGURACIÓN
REM ====================================

cls
echo.
echo ============================================================
echo FORMATEADOR DE ARCHIVOS SQL
echo ============================================================
echo.

REM Validar que el directorio está configurado
if "%DIRECTORIO%"=="" (
    echo ERROR: No has configurado el DIRECTORIO
    echo.
    echo Edita este archivo y establece la variable DIRECTORIO
    echo Ejemplo: set DIRECTORIO=C:\MisScripts
    echo.
    pause
    exit /b 1
)

REM Validar que el directorio existe
if not exist "%DIRECTORIO%" (
    echo ERROR: El directorio no existe: %DIRECTORIO%
    echo.
    echo Verifica que la ruta es correcta.
    echo.
    pause
    exit /b 1
)

echo Configuración:
echo   Directorio: %DIRECTORIO%
echo   Tipo de archivo: *.%TIPO_ARCHIVO%
echo   Tipo de retorno: %TIPO_RETORNO%
echo.

REM Ejecutar el formateador
echo Iniciando el formateador...
echo.

.\formatadorscripts.exe -dir "%DIRECTORIO%" -type %TIPO_ARCHIVO% -ending %TIPO_RETORNO%

echo.
echo ============================================================
echo Proceso completado
echo ============================================================
echo.
pause
