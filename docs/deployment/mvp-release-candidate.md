# Nonify Core · v0.1.0-rc.2

**Estado:** candidato `v0.1.0-rc.2` consolidado sobre `main`; esta rama de integración incorpora la migración de producción a Neon PostgreSQL 18 y la reconciliación de la configuración local pendiente. La etiqueta `v0.1.0-rc.1` y su despliegue en producción no se modifican. No se integró MCP (`feat/nonify-mcp`); T072 y SC-010 siguen pendientes.

Este runbook reemplaza las instrucciones operativas de `v0.1.0-rc.1` para el candidato `v0.1.0-rc.2`: CI en GitHub Actions, publicación de imágenes versionadas en GHCR, PostgreSQL de producción en Neon y eliminación de PostgreSQL local del Compose de producción.

## Alcance de la entrega

- CI en PR y `main`: formato Go, `go vet`, Staticcheck, govulncheck, pruebas unitarias/de integración/concurrencia contra PostgreSQL descartable, instalación con lockfile de Bun, lint/typecheck, pruebas de frontend, build de producción, auditoría de dependencias, validación de Compose/migraciones y build de prueba de la imagen Docker.
- Publicación en GHCR mediante ejecución manual (`workflow_dispatch`) con confirmación explícita (`PUBLISH`): `linux/amd64`, etiquetas de release y commit, digest inmutable, SBOM y provenance. El disparador automático por etiqueta `v*.*.*` queda deshabilitado hasta autorización expresa. Las imágenes son privadas en `ghcr.io/dployar/clubmas`; nunca se construyen desde PR no confiables.
- Aprobación de producción: `.github/workflows/deploy-production.yml` es manual (`workflow_dispatch`), usa el environment `production` y acepta una versión `vX.Y.Z` o un digest `sha256:...`. Valida la referencia contra GHCR y emite un artefacto `deployment-manifest-<run_id>`; no abre SSH, no ejecuta despliegues remotos ni corre runners en el VPS.
- Producción sin PostgreSQL local: `compose.production.yml` ya no define el servicio `postgres`, el volumen `pgdata` ni `NONIFY_DB_ENV_FILE`. La aplicación, worker y scheduler usan la URL pooled de Neon mediante `DATABASE_URL` en el archivo de entorno de la app. `DATABASE_DIRECT_URL`, `NONIFY_DIRECT_DATABASE_URL` y `NONIFY_RESTORE_DATABASE_URL` se fuerzan vacíos en el runtime para que la URL directa nunca entre al contenedor de aplicación.
- Migraciones y respaldos usan la conexión directa a Neon (sin `-pooler`) desde un archivo de operador separado. El cliente PostgreSQL corre en un contenedor efímero `postgres:18-alpine`; no se crea una base local ni un volumen persistente.
- Horarios comerciales: editor visual reutilizable en Vue con días de lunes a domingo, apertura/cierre en formato 24 h (`America/Asuncion`), copia de horarios y validación en cliente y servidor. El formato almacenado continúa siendo `{"lunes":"08:00-18:00", ...}`; no requiere migración de base de datos.

## Infraestructura y presupuesto

- Un Droplet básico x86-64, 1 vCPU, 1 GiB RAM y 25 GiB de disco, con 2 GiB de swap. Construir fuera del host. PostgreSQL es gestionado por Neon, fuera del Droplet: Compose asigna 508 MiB a app, worker, scheduler y Nginx (180 + 140 + 140 + 48). Medir memoria disponible, CPU, swap, disco y reinicios durante el ensayo de producción. [Droplets](https://www.digitalocean.com/pricing/droplets) · [Neon](https://neon.com/pricing)
- `app.nonify.app` es el host servido por Nginx y el origen canónico de sesiones, cupones y enlaces por correo; la consolidación de dominios públicos se evalúa en su integración correspondiente. Publicar el registro proxied de app, emitir certificado para app, usar Full (strict) y conservar DNS de correo de Resend. Preservar reglas existentes hasta autorizar los cambios. No publicar el host MCP. [Full (strict)](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full-strict/) · [Redirect Rules](https://developers.cloudflare.com/rules/url-forwarding/)
- El firewall del proveedor permite 80/443 al origen exclusivamente desde rangos vigentes de Cloudflare. Cargar esos mismos rangos en el archivo real-IP de Nginx con `real_ip_header CF-Connecting-IP;`. La aplicación confía solo en la IP fija de Nginx en la red interna. El backend carece de puertos publicados; PostgreSQL vive en Neon y solo se accede por TLS desde la aplicación. Acceso SSH por WireGuard con claves individuales de operadores, filtrado del puerto UDP de la VPN y SSH permitido solo por su interfaz y acceso de recuperación fuera de banda. Probar primero la VPN antes de retirar el acceso SSH transitorio. El panel web sigue protegido por autenticación, correo verificado y rol. Si el CEO exige VPN para `/admin` web, aplicar una regla de acceso en el borde y comprobar que las rutas de invitación y verificación siguen accesibles.
- Staging privado y opcional, vinculado a IP VPN con nombre, proyecto, bases, credenciales, rangos IP y volúmenes propios. Mantenerlo apagado si afecta recursos de producción. No condiciona este lanzamiento.

| Rubro | USD/mes |
|---|---:|
| Droplet básico | 6,00 |
| Backup semanal del Droplet, opcional dentro del tope | 1,20 |
| WireGuard autogestionado en el mismo VPS | 0,00 de licencia |
| Neon PostgreSQL Free (proyecto `Nonify-Prod`) | 0,00 |
| Backup externo cifrado en almacenamiento existente autorizado | 0,00 de costo incremental si se confirma |
| Cloudflare y Resend | 0,00 sujetos a elegibilidad y cuota |

**Tope aprobado: USD 7,20/mes más impuestos.** Los USD 19/27 previos eran USD 6 de Droplet + USD 5 de Spaces + USD 8/16 de Tailscale Standard para uno/dos operadores, sin snapshot. WireGuard elimina el cargo por asiento y requiere gestionar claves, revocación y acceso de emergencia. Confirmar un destino privado externo existente, con retención y una restauración comprobada. Si no existe, el costo incremental indispensable propuesto es USD 5/mes por Spaces Standard, sujeto a autorización. Se puede prescindir del snapshot opcional para priorizar el respaldo externo. Resend Free limita a 100 envíos diarios. [WireGuard](https://www.wireguard.com/) · [Precios Spaces](https://www.digitalocean.com/pricing/spaces-object-storage) · [Backups DigitalOcean](https://www.digitalocean.com/products/backups) · [Tailscale Standard](https://tailscale.com/pricing) · [Resend](https://resend.com/pricing)

## Neon PostgreSQL (producción)

Datos verificados del proyecto configurado:

| Campo | Valor |
|---|---|
| Proyecto Neon | `Nonify-Prod` (`silent-darkness-01943743`) |
| Región | `aws-us-east-2` |
| Versión | PostgreSQL 18.7 |
| Rama | `production` (`br-late-night-bdwgfzwt`) |
| Base | `nonify_prod` |
| Estado | Producción inicializada y cutover ejecutado el 2026-12-16; ver `neon-production-migration.md` |
| Rol de ejecución | `nonify_app` por conexión pooled (host terminado en `-pooler`), con permisos por defecto sobre tablas y secuencias futuras |
| Rol de migraciones/backups | `neondb_owner` por conexión directa (sin `-pooler`) |
| TLS | `sslmode=require` y `channel_binding=require` |

Configuración local de secretos (ignorados por Git, modo `0600`, nunca se imprimen):

- `.env.prod`: solo variables que consume la aplicación (incluida `DATABASE_URL` pooled de `nonify_app`). Es el archivo `NONIFY_APP_ENV_FILE` en el VPS y se carga como `env_file` del runtime; por eso no debe contener `DATABASE_DIRECT_URL` ni sus alias, que igualmente quedan forzados a vacío en `compose.production.yml` como defensa en profundidad.
- `.env.migration`: solo `DATABASE_DIRECT_URL` con la conexión directa de `neondb_owner`, más el lugar para `NONIFY_RESTORE_DATABASE_URL` de una base `restore_*` de ensayo. Es el archivo `NONIFY_MIGRATION_ENV_FILE` en el VPS. Se mantiene el alias legado `NONIFY_DIRECT_DATABASE_URL` por compatibilidad.

No hay archivo `db.env`: PostgreSQL es el proyecto Neon `Nonify-Prod` (organización Dployar, plan Free, región `aws-us-east-2`). No se transfirieron datos ficticios de QA locales a producción. El cutover de producción a Neon se ejecutó el 2026-12-16; el PostgreSQL local quedó detenido con su volumen y respaldos preservados.

El pooler de Neon usa PgBouncer en modo transacción con `max_prepared_statements=1000`. El driver de Nonify es pgx, que usa sentencias preparadas a nivel de protocolo, por lo que es compatible. No usar el pooler para migraciones: requieren sesión estable, bloqueos de asesoría y `DB_MAX_CONNECTIONS` de al menos 2. Si aparece una incompatibilidad transaccional, usar la cadena directa con `DB_MAX_CONNECTIONS` limitado y registrarlo en la bitácora de despliegue. Compose borra `DATABASE_DIRECT_URL`, `NONIFY_DIRECT_DATABASE_URL` y `NONIFY_RESTORE_DATABASE_URL` del contenedor de aplicación; los comandos de operador leen la URL directa del archivo del host y la pasan solo como `DATABASE_URL` cuando corresponde migrar o respaldar.

### Procedimiento de cutover autorizado (2026-12-16)

Neon comenzó vacío. El procedimiento ejecutado, conservado para recuperación y futuros entornos:

1. Detener escrituras y generar un respaldo cifrado verificado del PostgreSQL local.
2. Verificar el respaldo en una base `restore_*` de Neon y después restaurarlo en `nonify_prod` con la conexión directa mediante una operación manual autorizada (`pg_restore`/`psql`; el script `postgres.sh` solo restaura en bases `restore_*` por seguridad); comprobar recuentos y claves foráneas.
3. Ejecutar las migraciones pendientes con la conexión directa y volver a comprobar recuentos.
4. Cambiar `DATABASE_URL` al pooler de Neon, redesplegar y verificar `/up`, login, cupones y cola.
5. Conservar el volumen local intacto hasta cerrar la aceptación. No borrar la base anterior.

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
- `/srv/nonify/config/migration.env`: `DATABASE_DIRECT_URL` directa a Neon, sin `-pooler` (acepta el alias legado `NONIFY_DIRECT_DATABASE_URL`).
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
3. Lee `DATABASE_DIRECT_URL` desde `NONIFY_MIGRATION_ENV_FILE`. Si se indica `--backup ARCHIVE`, ejecuta un `pg_dump` por la conexión directa a Neon con el cliente efímero.
4. Guarda `compose.env.previous` y actualiza `NONIFY_IMAGE` en `compose.env` de forma atómica.
5. Ejecuta `app migrate --force` con la imagen nueva pasando la conexión directa como `DATABASE_URL` (no hay servicio PostgreSQL local que esperar).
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

`rollback-production.sh` restaura `compose.env.previous` (validando que no use `latest`), vuelve a levantar `app`, `worker`, `scheduler` y `nginx` y comprueba `/up`. No revierte datos ni elimina bases. El rollback automático de `deploy-production.sh` también revierte solo imagen y configuración: si `migrate --force` ya aplicó migraciones y la versión anterior no es compatible con el esquema nuevo, no alcanza con volver a la imagen previa; hay que restaurar el último respaldo verificado en una base `restore_*` de Neon, conciliar escrituras y cambiar el destino de la aplicación con autorización expresa. Conservar la base actual hasta completar esa conciliación.

## Backup y restauración con Neon

`docker/scripts/postgres.sh` ya no usa `docker compose exec postgres`: exige una URL directa de Neon (rechaza `-pooler`) y usa un contenedor efímero del cliente PostgreSQL 18 (`NONIFY_PG_CLIENT_IMAGE` permite ajustar la imagen si Neon actualiza de versión mayor). El dump lógico conserva el formato custom de `pg_dump`.

El plan Free de Neon ofrece 6 horas de historial (hasta 1 GB de cambios) para instant restore y un único snapshot manual. No hay snapshots programados en Free. Ese historial es corto y no cubre errores detectados tarde, pérdida de la cuenta ni corrupción lógica: el respaldo externo cifrado con retención definida sigue siendo obligatorio antes de admitir clientes reales.

```bash
# Backup (usar la URL directa de neondb_owner; no imprimirla en logs).
umask 077
stamp=$(date -u +%Y%m%dT%H%M%SZ)
archive="/home/nonify/nonify-backups/nonify-$stamp.dump"
DATABASE_DIRECT_URL='postgresql://...' sh docker/scripts/postgres.sh backup "$archive"
age -r "$BACKUP_AGE_RECIPIENT" -o "$archive.age" "$archive"
# Copiar $archive.age al destino externo cifrado que se autorice (S3/Spaces u otro).
```

El destino externo duradero sigue siendo un requisito pendiente de autorización. Mantener la llave de descifrado fuera del VPS y verificar una restauración antes de admitir clientes reales.

```bash
# Restauración de ensayo en una base Neon nueva llamada restore_* (nunca en nonify_prod).
# Opción A: indicar el nombre de la base restore_*; el script la crea con la conexión directa.
DATABASE_DIRECT_URL='postgresql://...' \
    sh docker/scripts/postgres.sh restore ./verified.dump restore_aceptacion_20261218

# Opción B: crear la base/rama de ensayo con la consola o API de Neon y pasar su URL directa.
DATABASE_DIRECT_URL='postgresql://...' \
NONIFY_RESTORE_DATABASE_URL='postgresql://.../restore_aceptacion?...' \
  sh docker/scripts/postgres.sh restore ./verified.dump

# Comprobar recuentos en la base restaurada (sin reutilizar la URL de producción).
export DATABASE_URL='postgresql://.../restore_aceptacion?...'
docker run --rm -it -e DATABASE_URL postgres:18-alpine \
    sh -ec 'exec psql "$DATABASE_URL" -c "select count(*) from users"'
```

El script valida que el destino sea una URL directa con base `restore_*` (o un nombre `restore_*` seguro), que el archivo sea un dump restaurable y que no se restaure sobre la base de aplicación. No usar bases reales para ensayos. No ejecutar `docker compose down -v` ni podar volúmenes o bases. Si se restaura desde un respaldo externo, descargar y descifrar en entorno aislado antes de comprobar.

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
# (los jobs de CI levantan PostgreSQL 18 descartable para pruebas y migraciones;
# la validación de Compose requiere las variables NONIFY_IMAGE, NONIFY_APP_ENV_FILE,
# NONIFY_HOST, NONIFY_TLS_DIR y NONIFY_REAL_IP_CONF, como en el job validation)
NONIFY_IMAGE=ghcr.io/dployar/clubmas:ci-validation \
NONIFY_APP_ENV_FILE=/tmp/nonify-ci/app.env \
NONIFY_HOST=app.example.test \
NONIFY_TLS_DIR=/tmp/nonify-ci/tls \
NONIFY_REAL_IP_CONF=/tmp/nonify-ci/real-ip.conf \
  docker compose -f compose.production.yml config --quiet
docker build --platform linux/amd64 -f docker/Dockerfile -t nonify-ci:test .
```

Las pruebas de CI nunca se conectan a Neon producción; usan únicamente PostgreSQL descartable del runner. El workflow de publicación no se dispara desde pull requests y el de despliegue solo se ejecuta manualmente con aprobación del environment `production`.

## Pendientes para habilitar clientes reales

- ~~Autorización expresa para el cutover de producción a Neon, backup verificado previo y migración controlada~~ (ejecutado el 2026-12-16; la base local anterior se conserva).
- Confirmar y autorizar un destino externo duradero para backups cifrados y probar una restauración completa.
- Desplegar el candidato con Turnstile y las notificaciones del formulario. Resend quedó verificado el 2026-12-16 (dominio `nonify.app` verificado y correo de prueba entregado a `delivered@resend.dev`); falta confirmar los buzones `hola@` y `beneficios@`.
- Validar el túnel WireGuard desde el equipo operador antes de restringir el acceso administrativo.
- Completar aprobaciones comerciales, legales, fiscales y de privacidad del piloto.
- MCP sigue en NO-GO (T072 y SC-010 pendientes). No integrar `feat/nonify-mcp`.
