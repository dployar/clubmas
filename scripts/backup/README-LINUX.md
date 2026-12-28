# Backups independientes de Windows (Neon → Droplet → externo)

**Estado**: scripts y unidades systemd preparados; **no instalados** en el Droplet.
No copiar la clave privada `age` al servidor. El servidor solo recibe la clave
pública (`AGE_RECIPIENT`).

## Arquitectura objetivo

`Neon PostgreSQL 18` → `pg_dump 18` nativo en el Droplet (streaming) → `age`
(clave pública) → archivo `.dump.age` + manifiesto SHA-256 → subida externa
privada (R2 u otro destino rclone autorizado) → verificación de hash remoto.

Windows/WSL queda como mecanismo secundario de recuperación y restauración, no
como único mecanismo de respaldo.

## Componentes preparados

| Archivo | Rol |
|---|---|
| `neon-backup-linux.sh` | Backup diario con exclusión mutua, reintentos, límites y verificación de subida |
| `check-backup-health.sh` | Verificación independiente de frescura, integridad, plaintext, espacio, remoto y restauración |
| `restore-verify.sh` | Prueba de restauración en equipo operador con clave privada age |
| `systemd/nonify-backup.service` + `.timer` | Ejecución diaria 03:30 America/Asuncion, `Persistent=true` |
| `systemd/nonify-backup-health.service` + `.timer` | Chequeo independiente diario 08:00 |
| `systemd/backup.env.example` | Configuración sin secretos; PGPASSFILE separado |

## Requisitos de instalación (solo con autorización específica)

1. Crear usuario de servicio dedicado `nonify-backup` sin sudo ni grupo docker.
2. Instalar únicamente `pg_dump`/`pg_restore` de PostgreSQL 18 (paquete cliente)
   y `age`; `rclone` si se autoriza destino externo.
3. Crear `/etc/nonify-backup/` (0700, `nonify-backup`):
   - `backup.env` (0600) desde `systemd/backup.env.example`.
   - `pgpass` (0600) con formato libpq; nunca pasar contraseña por argumentos.
   - `healthcheck.token` (0600) solo si se configura healthcheck externo.
4. Instalar scripts en `/usr/local/lib/nonify/` con permisos 0755 root.
5. Instalar unidades en `/etc/systemd/system/`; `systemctl daemon-reload` y
   habilitar timers solo tras autorización y prueba local.
6. Crear `/var/lib/nonify-backup` y `/var/log/nonify-backup` propiedad del usuario
   de servicio (0700/0750).
7. Configurar `EXTERNAL_REMOTE` y credenciales rclone de alcance mínimo, o dejar
   `REQUIRE_UPLOAD=1` y no habilitar el timer hasta que exista destino autorizado.

## Propiedades de seguridad

- `pg_dump` escribe por FIFO hacia `age`; no hay `plaintext` persistente.
- Manifiesto con `plaintext_sha256` y `encrypted_sha256`; verificación de subida
  por `rclone cat | sha256sum` (no solo tamaño).
- `flock` evita ejecuciones simultáneas; `systemd` agrega `Persistent=true` y
  límites `CPUQuota`, `MemoryMax`, `TasksMax`.
- `PGPASSFILE` con permisos 600/400; URL rechaza contraseña embebida y
  `sslmode=disable` únicamente para la excepción de prueba en loopback; la operación requiere `sslmode=verify-full`.
- La clave privada age no se copia al Droplet; `restore-verify.sh` exige el
  archivo de identidad en el equipo operador y borra el dump temporal con
  `shred`.
- No se elimina nada automáticamente: `RETENTION_DAYS=0` por defecto y la
  retención destructiva está bloqueada hasta aprobar D-11.

## Prueba local aislada

Se puede probar contra un PostgreSQL descartable en `/tmp` con un `age-keygen`
temporal y `REQUIRE_UPLOAD=0`. No usar credenciales de producción ni ejecutar
instalación en el Droplet sin autorización.
