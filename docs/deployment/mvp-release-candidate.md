# Nonify Core · v0.1.0-rc.2

**Estado:** candidato local en el worktree `.worktrees/v0.1.0-rc.2`, rama `chore/v0.1.0-rc.2`, preparado sobre `main` (`f4af9fa`). La etiqueta `v0.1.0-rc.1` y su despliegue en producción no se modifican. No se integró MCP (`feat/nonify-mcp`); T072 y SC-010 siguen pendientes.

Este runbook reemplaza las instrucciones operativas de `v0.1.0-rc.1` para el candidato `v0.1.0-rc.2`: CI en GitHub Actions, publicación de imágenes versionadas en GHCR, PostgreSQL de producción en Neon y eliminación de PostgreSQL local del Compose de producción.

## Alcance de la entrega

- CI en PR y `main`: formato Go, `go vet`, Staticcheck, govulncheck, pruebas unitarias/de integración/concurrencia contra PostgreSQL descartable, instalación con lockfile de Bun, lint/typecheck, pruebas de frontend, build de producción, auditoría de dependencias, validación de Compose/migraciones y build de prueba de la imagen Docker.
- Publicación en GHCR mediante ejecución manual (`workflow_dispatch`) con confirmación explícita (`PUBLISH`): `linux/amd64`, etiquetas de release y commit, digest inmutable, SBOM y provenance. El disparador automático por etiqueta `v*.*.*` queda deshabilitado hasta autorización expresa. Las imágenes son privadas en `ghcr.io/dployar/clubmas`; nunca se construyen desde PR no confiables.
- Aprobación de producción: `.github/workflows/deploy-production.yml` es manual (`workflow_dispatch`), usa el environment `production` y acepta una versión `vX.Y.Z` o un digest `sha256:...`. Valida la referencia contra GHCR y emite un artefacto `deployment-manifest-<run_id>`; no abre SSH, no ejecuta despliegues remotos ni corre runners en el VPS.
- Producción sin PostgreSQL local: `compose.production.yml` ya no define el servicio `postgres`, el volumen `pgdata` ni `NONIFY_DB_ENV_FILE`. La aplicación, worker y scheduler usan la URL pooled de Neon mediante `DATABASE_URL` en el archivo de entorno de la app.
- Migraciones y respaldos usan la conexión directa a Neon (sin `-pooler`) desde un archivo de operador separado. El cliente PostgreSQL corre en un contenedor efímero `postgres:18-alpine`; no se crea una base local ni un volumen persistente.
- Horarios comerciales: editor visual reutilizable en Vue con días de lunes a domingo, apertura/cierre en formato 24 h (`America/Asuncion`), copia de horarios y validación en cliente y servidor. El formato almacenado continúa siendo `{"lunes":"08:00-18:00", ...}`; no requiere migración de base de datos.

## Neon PostgreSQL (producción)

Datos verificados del proyecto configurado:

| Campo | Valor |
|---|---|
| Proyecto Neon | `Nonify-Prod` (`silent-darkness-01943743`) |
| Región | `aws-us-east-2` |
| Versión | PostgreSQL 18.7 |
| Rama | `production` (`br-late-night-bdwgfzwt`) |
| Base | `nonify_prod` |
| Estado | Vacía: 0 tablas al momento de la configuración; no se ejecutó cutover ni migración de producción |
| Rol de ejecución | `nonify_app` por conexión pooled (host terminado en `-pooler`), con permisos por defecto sobre tablas y secuencias futuras |
| Rol de migraciones/backups | `neondb_owner` por conexión directa (sin `-pooler`) |
| TLS | `sslmode=require` y `channel_binding=require` |

Configuración local de secretos (ignorados por Git, modo `0600`, nunca se imprimen):

- `.env.prod`: solo variables que consume la aplicación (incluida `DATABASE_URL` pooled de `nonify_app`). Es el archivo `NONIFY_APP_ENV_FILE` en el VPS.
- `.env.migration`: solo `NONIFY_DIRECT_DATABASE_URL` con la conexión directa de `neondb_owner`, más el lugar para `NONIFY_RESTORE_DATABASE_URL` de una base `restore_*` de ensayo. Es el archivo `NONIFY_MIGRATION_ENV_FILE` en el VPS.

No se transfirieron datos ficticios de QA locales a producción. La migración de datos y el cutover de producción requieren autorización expresa y un backup verificado previo; hasta entonces producción continúa con la versión y base anteriores.

## Publicación y aprobación de la imagen

1. Integrar el candidato en `main` con autorización expresa y crear la etiqueta `v0.1.0-rc.2` sobre el commit verificado.
2. La publicación automática por etiqueta está deshabilitada durante la integración RC.2. Cuando se autorice, crear la etiqueta y ejecutar manualmente `Publish Docker image to GHCR` con `confirm=PUBLISH` (input requerido) y, si se despacha desde una rama, `version=vX.Y.Z` apuntando al commit seleccionado. El workflow usa `contents: read` global y `packages: write` solo en el job de publicación, con acciones fijadas a SHAs verificados.
3. El registro de release emite un artefacto `release-image-v0.1.0-rc.2` con `release-image.env`; contiene `image`, `version`, `commit`, `digest`, `ref` (`ghcr.io/dployar/clubmas@sha256:...`) y las etiquetas aplicadas. Nunca se usa `latest` como única referencia.
4. Ejecutar manualmente `Approve production deployment` indicando `version` o `digest` y el input obligatorio `authorized=APPROVED`. El environment `production` debe tener revisores aprobados en GitHub. El job verifica que la imagen exista en GHCR y que el digest coincida, y sube `deployment-manifest-<run_id>`.
5. Descargar el manifiesto aprobado y transferirlo por VPN al VPS. El workflow no inicia sesión SSH ni modifica el servidor.

## Preparación en el VPS (por VPN)

El VPS conserva el proyecto `nonify-prod` y sus volúmenes de datos de aplicación, pero ya no requiere el volumen `pgdata` de PostgreSQL. No ejecutar `docker compose down -v`, `docker volume prune` ni borrar bases antiguas antes de completar la transición autorizada.

Configuración esperada en `/srv/nonify/config` (modo `0600` para archivos con secretos):

```dotenv
# /srv/nonify/config/compose.env
NONIFY_IMAGE=ghcr.io/dployar/clubmas@sha256:<digest-aprobado>
NONIFY_HOST=app.nonify.app
NONIFY_APP_ENV_FILE=/srv/nonify/config/app.env
NONIFY_TLS_DIR=/srv/nonify/config/tls
NONIFY_REAL_IP_CONF=/srv/nonify/config/real-ip.conf
```

- `/srv/nonify/config/app.env`: variables de aplicación (equivale a `.env.prod`), incluida `DATABASE_URL` pooled de Neon.
- `/srv/nonify/config/migration.env`: `NONIFY_DIRECT_DATABASE_URL` directa a Neon, sin `-pooler`.
- Para descargar la imagen privada, usar credenciales GHCR de solo lectura (`read:packages`) mediante `GHCR_READ_TOKEN` y `GHCR_USERNAME`, o un `docker login ghcr.io` previo con esas credenciales. No usar tokens con escritura en el VPS ni incluirlos en el repositorio.

## Despliegue en el VPS

Ejecutar desde el directorio de la release en el VPS (con las utilidades de Compose y el manifiesto ya transferidos por VPN):

```bash
set -eu
cd /srv/nonify/releases/v0.1.0-rc.2
export NONIFY_COMPOSE_ENV=/srv/nonify/config/compose.env
export NONIFY_COMPOSE_PROJECT=nonify-prod
export NONIFY_MIGRATION_ENV_FILE=/srv/nonify/config/migration.env
export GHCR_USERNAME='<usuario-ghcr-solo-lectura>'
export GHCR_READ_TOKEN='<token-read-packages>' # o usar docker login previo

# Verificar el manifiesto aprobado antes de ejecutar.
cat deployment-manifest.env

# Config check + backup previo opcional + migraciones + actualización + health checks.
sh docker/scripts/deploy-production.sh deployment-manifest.env \
  --backup "/home/nonify/nonify-backups/nonify-$(date -u +%Y%m%dT%H%M%SZ).dump"
```

El script `deploy-production.sh`:

1. Rechaza referencias sin digest, imágenes ajenas a `ghcr.io/dployar/clubmas` o `latest`.
2. Valida `compose.production.yml` antes de cambiar la configuración y descarga la imagen por digest verificando `RepoDigests`.
3. Si se indica `--backup ARCHIVE`, ejecuta un `pg_dump` por la conexión directa a Neon con el cliente efímero.
4. Guarda `compose.env.previous` y actualiza `NONIFY_IMAGE` en `compose.env` de forma atómica.
5. Ejecuta `app migrate --force` con la imagen nueva (no hay servicio PostgreSQL local que esperar).
6. Levanta/actualiza `app`, `worker`, `scheduler` y `nginx` con `compose up -d --wait`; verifica `/up` dentro de la app y, si hay `curl` y `NONIFY_HOST`, también `https://<host>/up`.
7. Ante fallo de migración, arranque o health check, restaura `compose.env.previous` e intenta volver a levantar la imagen anterior.

No se construyen imágenes en el VPS. No se eliminan volúmenes ni bases.

## Rollback

```bash
set -eu
cd /srv/nonify/releases/v0.1.0-rc.2
export NONIFY_COMPOSE_ENV=/srv/nonify/config/compose.env
export NONIFY_COMPOSE_PROJECT=nonify-prod
sh docker/scripts/rollback-production.sh
```

`rollback-production.sh` restaura `compose.env.previous` (validando que no use `latest`), vuelve a levantar `app`, `worker`, `scheduler` y `nginx` y comprueba `/up`. No revierte datos ni elimina bases. Si el esquema dejó de ser compatible o hay corrupción, conservar la base actual, restaurar el último respaldo verificado en una base `restore_*` de Neon y conciliar escrituras antes de cambiar el destino de la aplicación, con autorización.

## Backup y restauración con Neon

`docker/scripts/postgres.sh` ya no usa `docker compose exec postgres`: exige una URL directa de Neon (rechaza `-pooler`) y usa un contenedor efímero del cliente PostgreSQL 18. El dump lógico conserva el formato custom de `pg_dump`.

```bash
# Backup (usar la URL directa de neondb_owner; no imprimirla en logs).
umask 077
stamp=$(date -u +%Y%m%dT%H%M%SZ)
archive="/home/nonify/nonify-backups/nonify-$stamp.dump"
NONIFY_DIRECT_DATABASE_URL='postgresql://...' sh docker/scripts/postgres.sh backup "$archive"
age -r "$BACKUP_AGE_RECIPIENT" -o "$archive.age" "$archive"
# Copiar $archive.age al destino externo cifrado que se autorice (S3/Spaces u otro).
```

El destino externo duradero sigue siendo un requisito pendiente de autorización. Mantener la llave de descifrado fuera del VPS y verificar una restauración antes de admitir clientes reales.

```bash
# Restauración de ensayo en una base Neon nueva llamada restore_* (nunca en nonify_prod).
# Crear la base/rama de ensayo con la consola o API de Neon y obtener su URL directa.
NONIFY_DIRECT_DATABASE_URL='postgresql://...' \
NONIFY_RESTORE_DATABASE_URL='postgresql://.../restore_aceptacion?...' \
  sh docker/scripts/postgres.sh restore ./verified.dump
```

El script valida que el destino sea una URL directa con base `restore_*`, que el archivo sea un dump restaurable y que el destino no coincida con la URL de producción. No usar bases reales para ensayos. No ejecutar `docker compose down -v` ni podar volúmenes o bases.

## Verificación de CI y release

Comandos equivalentes a los jobs de CI y Security (todos deben pasar antes de etiquetar):

```bash
# Backend
test -z "$(gofmt -l .)"
go mod verify
go vet ./...
staticcheck ./...
go test -race -p 1 -count=1 ./...
govulncheck ./... # security.yml

# Frontend
bun install --frozen-lockfile
bun run check
bun run test:frontend
bun run build
bun run types:check
bun audit # security.yml

# Compose, migraciones descartables e imagen
# (los jobs de CI levantan PostgreSQL 18 descartable para pruebas y migraciones)
docker compose -f compose.production.yml config --quiet
docker build --platform linux/amd64 -f docker/Dockerfile -t nonify-ci:test .
```

Las pruebas de CI nunca se conectan a Neon producción; usan únicamente PostgreSQL descartable del runner. El workflow de publicación no se dispara desde pull requests y el de despliegue solo se ejecuta manualmente con aprobación del environment `production`.

## Pendientes para habilitar clientes reales

- Autorización expresa para el cutover de producción a Neon, backup verificado previo y migración controlada; decidir si se conserva o descarta la base local anterior.
- Confirmar y autorizar un destino externo duradero para backups cifrados y probar una restauración completa.
- Configurar la clave de Resend en producción y verificar envío real de correos.
- Validar el túnel WireGuard desde el equipo operador antes de restringir el acceso administrativo.
- Completar aprobaciones comerciales, legales, fiscales y de privacidad del piloto.
- MCP sigue en NO-GO (T072 y SC-010 pendientes). No integrar `feat/nonify-mcp`.
