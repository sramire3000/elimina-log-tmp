# elimina-log-tmp

Compilar:

```bash
go build -o findTemporales main.go
```

Ejecutar:

```bash
./findTemporales
```

Mejoras incluidas para Linux y Windows:

- Detección automática de directorios temporales del sistema.
- Limpieza de temporales de navegadores: Edge, Chrome, Brave, Firefox y Vivaldi.
- Selección interactiva de navegadores a limpiar (uno, varios o todos).
- Limpieza de archivos temporales por extensión (`.tmp`, `.log`, `.temp`, `.dmp`, `.part`, `.crdownload`) sin distinguir mayúsculas/minúsculas.
- Filtro de seguridad por antigüedad (solo archivos de más de 24 horas).
- Confirmación antes de eliminar y registro en `resultados.txt`.

Nota:

- Para una limpieza más completa de temporales de navegador, cierra los navegadores antes de ejecutar la opción automática.

