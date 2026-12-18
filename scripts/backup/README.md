# Backups de Neon

`neon-backup.sh` produce un `pg_dump` en formato custom por conexión directa a
Neon, lo cifra con `age`, registra SHA-256 del contenido original y del archivo
cifrado, y elimina el texto claro con `shred`. No borra backups salvo que se
habilite explícitamente la retención.

## Variables (sin valores en el repositorio)

| Variable | Obligatoria | Descripción |
|---|---|---|
| `DATABASE_DIRECT_URL` | Sí | Conexión directa de Neon, sin `-pooler` |
| `BACKUP_DIR` | Sí | Destino externo autorizado, fuera del repositorio |
| `AGE_RECIPIENT` | Sí* | Destinatario age |
| `AGE_KEY_FILE` | Sí* | Alternativa: archivo de identidad age (600) |
| `RETENTION_DAYS` | No | 0 por defecto (no elimina) |
| `RETENTION_APPLY` | No | 1 para aplicar la retención |
| `VERIFY` | No | 1 para descifrar y comprobar el hash |

\* Se requiere `AGE_RECIPIENT` o `AGE_KEY_FILE`.

## Ejecución manual

```sh
DATABASE_DIRECT_URL="$(sed -n 's/^DATABASE_DIRECT_URL=//p' .env.migration)" \
BACKUP_DIR="$HOME/nonify-backups" \
AGE_KEY_FILE="$HOME/.config/nonify/age.key" \
VERIFY=1 sh scripts/backup/neon-backup.sh
```

## Restauración aislada

```sh
age -d -i ~/.config/nonify/age.key -o /tmp/restore.dump <ARCHIVO>.age
NONIFY_PG_CLIENT_IMAGE=postgres:18-alpine \
DATABASE_DIRECT_URL=<postgres-18-desechable> \
  sh docker/scripts/postgres.sh restore /tmp/restore.dump restore_verificacion
shred -u /tmp/restore.dump
```

Verificar conteos de tablas, filas y restricciones contra el manifiesto antes de
considerar el backup válido.

## Programación desde WSL

```cron
# crontab -e  (usuario operador)
30 3 * * * cd /home/brite/repos/clubmas && . ./.env.backup && sh scripts/backup/neon-backup.sh >> "$HOME/nonify-backups/backup.log" 2>&1
```

**Limitación real:** WSL y sus tareas programadas solo se ejecutan mientras
Windows esté encendido y la distribución esté activa. Para ejecución diaria
confiable, programar desde el Programador de tareas de Windows invocando
`wsl.exe -d Ubuntu-24.04 -- ...`, o desde un host Linux siempre encendido. No se
contrata almacenamiento adicional: el destino debe ser uno existente y
autorizado.

## Retención

Por defecto no se elimina ningún backup. Antes de activar `RETENTION_DAYS`,
revisar los candidatos que imprime el script y obtener aprobación explícita.
