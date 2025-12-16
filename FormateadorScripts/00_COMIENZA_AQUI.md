# 🎯 COMIENZA AQUI

## ¡Bienvenido al Formateador de Archivos SQL!

Has recibido una **aplicación profesional lista para usar** que normaliza encoding y retornos de carro en archivos SQL.

---

## ⚡ 30 Segundos para Empezar

```powershell
# 1. Abre PowerShell
# 2. Copia y pega esto:
cd "C:\Area\Formacion\Go\FormateadorScripts"
.\formatadorscripts.exe -dir "C:\Tu\Carpeta\SQL"
```

¡Eso es! El programa hará el resto automáticamente.

---

## 📖 ¿Qué leer primero?

### Para usar inmediatamente (5 min)
👉 **[INICIO_RAPIDO.md](INICIO_RAPIDO.md)**

### Para entender todo (15 min)
👉 **[README.md](README.md)**

### Si tienes dudas (5 min)
👉 **[FAQ.md](FAQ.md)**

### Para ver el proyecto (2 min)
👉 **[RESUMEN_VISUAL.txt](RESUMEN_VISUAL.txt)**

### Proyecto completado (validación)
👉 **[VALIDACION.md](VALIDACION.md)**

---

## 🚀 ¿Qué hace el programa?

**Detecta:**
- ✓ Si tu archivo NO está en UTF-8
- ✓ Si tu archivo tiene CRLF en lugar de LF

**Convierte:**
- ✓ Todo a UTF-8
- ✓ Todo a LF (o CRLF si lo especificas)

**Protege:**
- ✓ Crea backup automático
- ✓ Pregunta antes de modificar
- ✓ Genera reporte con todo lo que hizo

---

## 📦 ¿Qué incluye?

```
✓ formatadorscripts.exe    ← El programa (USAR ESTO!)
✓ Documentación completa   ← 9 archivos
✓ Código fuente (main.go)  ← Si necesitas modificar
✓ Scripts auxiliares       ← .bat y .ps1
✓ Archivos de prueba       ← ejemplo1.sql, ejemplo2.sql
```

---

## 🎯 Primeros Pasos

### Opción A: Línea de Comandos (Recomendado)

```powershell
.\formatadorscripts.exe -dir "C:\Ruta\A\Tus\Archivos"
```

### Opción B: Script Batch

1. Edita `ejecutar.bat`
2. Cambia `set DIRECTORIO=` a tu ruta
3. Doble click en `ejecutar.bat`

### Opción C: Ver Ayuda

```powershell
.\formatadorscripts.exe -help
```

---

## ⚠️ Importante

- El programa **NO modifica** nada hasta que confirmes
- Siempre crea **backup** antes de cualquier cambio
- Los backups están en una carpeta `backup_*` con timestamp
- Los archivos originales se actualizan **en su lugar**
- Se genera un reporte `REPORTE_CAMBIOS.md` con detalles

---

## ❓ Preguntas Rápidas

**P: ¿Es seguro?**
A: Sí, hace backup automático antes de cualquier cambio.

**P: ¿Necesito instalar Go?**
A: No, solo ejecuta el .exe

**P: ¿Puedo procesar cientos de archivos?**
A: Sí, es muy eficiente.

**P: ¿Qué pasa si hay un error?**
A: Tus archivos originales están en la carpeta backup_*

**P: ¿Puedo usar CRLF en lugar de LF?**
A: Sí: `.\formatadorscripts.exe -dir "C:\MiCarpeta" -ending CRLF`

---

## 📚 Documentación Completa

| Archivo | Para |
|---------|------|
| **INICIO_RAPIDO.md** | Empezar rápido |
| **README.md** | Documentación completa |
| **FAQ.md** | Preguntas frecuentes |
| **DESARROLLO.md** | Modificar o compilar |
| **COMPILACION.md** | Recompilar desde código |
| **INDICE.md** | Índice del proyecto |
| **VALIDACION.md** | Pruebas realizadas |
| **RESUMEN_VISUAL.txt** | Vista general |
| **LEEME.txt** | Información rápida |

---

## 🎁 Lo que obtienes

Después de ejecutar el programa:

1. **Carpeta backup** con archivos originales
2. **Archivos actualizados** con UTF-8 y LF
3. **REPORTE_CAMBIOS.md** con detalles

---

## 💻 Ejemplo Real

```powershell
# Ejecutar
.\formatadorscripts.exe -dir "C:\Database\Scripts"

# Resultado:
# ✅ Detecta 5 archivos SQL
# ❌ 3 de ellos tienen CRLF (no LF)
# ❌ 1 de ellos tiene Latin-1 (no UTF-8)
# ✅ 1 está perfecto

# Pregunta: ¿Actualizar?
# Responde: s

# Resultado:
# 📁 backup_20251216_120000/ creada
# 📝 ejemplo1.sql convertido
# 📝 ejemplo2.sql convertido
# 📝 ejemplo3.sql convertido
# 📝 ejemplo4.sql convertido
# 📄 REPORTE_CAMBIOS.md generado
```

---

## 🔗 Próximos Pasos

### Ahora (5 minutos)
1. ✅ Lee [INICIO_RAPIDO.md](INICIO_RAPIDO.md)
2. ✅ Ejecuta `.\formatadorscripts.exe -help`

### Después (5 minutos)
1. ✅ Prueba con un directorio real
2. ✅ Revisa el reporte generado
3. ✅ Valida que todo está correcto

### Compartir (opcional)
1. ✅ Copia la carpeta `FormateadorScripts` a otros equipos
2. ✅ Comparte [INICIO_RAPIDO.md](INICIO_RAPIDO.md) con colegas
3. ✅ No requiere instalación, ¡solo copiar!

---

## ✨ Características Destacadas

🔒 **Seguro**
- Backup automático
- Confirmación del usuario
- Sin modificaciones accidentales

🚀 **Rápido**
- Procesa cientos de archivos en segundos
- Sin dependencias externas
- Compilado nativo

📊 **Transparente**
- Muestra exactamente qué hace
- Genera reportes detallados
- Interfaz clara y amigable

🎛️ **Flexible**
- Parámetros configurables
- Múltiples tipos de archivo
- LF o CRLF según necesidad

---

## 📞 Si Tienes Problemas

1. 👉 **Consulta [FAQ.md](FAQ.md)** - Responde la mayoría de preguntas
2. 👉 **Revisa [DESARROLLO.md](DESARROLLO.md)** - Soluciones técnicas
3. 👉 **Verifica permisos** - Necesita lectura/escritura en los directorios
4. 👉 **Antivirus** - A veces bloquean el .exe, crea una excepción

---

## 🎓 Para Aprender

Si quieres entender cómo funciona:
- Lee `main.go` (bien documentado)
- Consulta [DESARROLLO.md](DESARROLLO.md)
- Experimenta modificando el código

Para recompilar después de cambios:
```powershell
go build -o formatadorscripts.exe main.go
```

---

## ✅ Checklist Antes de Usar

- [ ] He descargado la carpeta `FormateadorScripts`
- [ ] Veo el archivo `formatadorscripts.exe`
- [ ] Estoy en Windows 7 o superior
- [ ] Tengo acceso a los directorios con archivos SQL
- [ ] He leído [INICIO_RAPIDO.md](INICIO_RAPIDO.md) (recomendado)

---

## 🎉 ¡LISTO!

El programa está completamente funcional y probado.

### Comienza ahora mismo:

```powershell
.\formatadorscripts.exe -dir "C:\Tu\Carpeta\SQL"
```

---

## 📌 Información del Proyecto

| Propiedad | Valor |
|-----------|-------|
| **Nombre** | Formateador de Archivos SQL |
| **Versión** | 1.0 |
| **Lenguaje** | Go 1.21 |
| **Plataforma** | Windows 7+ |
| **Tamaño** | ~2.7 MB |
| **Dependencias** | Ninguna (en runtime) |
| **Licencia** | Código abierto |
| **Estado** | ✅ Completado y validado |

---

## 🚀 Comandos Rápidos

```powershell
# Ver ayuda
.\formatadorscripts.exe -help

# Procesar una carpeta
.\formatadorscripts.exe -dir "C:\MiCarpeta"

# Con parámetros personalizados
.\formatadorscripts.exe -dir "C:\MiCarpeta" -ending CRLF

# Procesar archivos tipo específico
.\formatadorscripts.exe -dir "C:\MiCarpeta" -type sql
```

---

## 🎁 Bonus: Scripts de Ayuda

**ejecutar.bat** - Script Batch (Windows CMD)
```batch
# Edita y cambia DIRECTORIO
# Luego doble click
```

**ejecutar.ps1** - Script PowerShell
```powershell
# Edita y cambia $DIRECTORIO
# Luego ejecuta: .\ejecutar.ps1
```

---

## 📖 Documento Principal

👉 **[INICIO_RAPIDO.md](INICIO_RAPIDO.md)** ← LEE ESTO PRIMERO

---

**¡Disfruta normalizando tus archivos SQL! 🎊**

Si tienes feedback o sugerencias, puedes modificar el código en `main.go` y recompilar.

```powershell
go build -o formatadorscripts.exe main.go
```

---

**Proyecto:** Formateador de Archivos SQL  
**Versión:** 1.0  
**Fecha:** 16 de Diciembre de 2025  
**Estado:** ✅ COMPLETADO

**¡Comienza ahora!** 🚀
