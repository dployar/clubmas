# Nonify Core · v0.1.0-rc.1

**Base técnica verificada:** `7d762576b37c1600f813b35ace3b8e27252360b4` en `chore/mvp-pre-launch-remediation`. `v0.1.0-rc.1` identifica el commit final integrado que contiene este runbook. Resolver el SHA definitivo con `git rev-parse v0.1.0-rc.1^{commit}`.

**Estado de partida:** `main` local y remoto apuntan a `caab93f47bdaee4d6b584f6aff7937827f28d4b9`. Desde la evaluación original se añadieron cero commits a main. Main es ancestro del candidato. La diferencia es de dos commits y 21 archivos. La integración puede ser fast-forward. Si se usa PR con merge commit, comprobar que el árbol resultante conserva el candidato técnico y añade únicamente el runbook.

- `af50e28` resuelve empaquetado con Bun y lockfile congelado, dependencias, CSV, arranque del primer administrador, Compose de producción, TLS, colas y recuperación. `7d76257` conserva la evidencia de la remediación. El runbook se incorpora en un commit de documentación sobre ese candidato.
- `git diff --check` pasó. Se revisaron archivos y líneas añadidas. La búsqueda acotada de patrones de llaves privadas, tokens conocidos y asignaciones de credenciales devolvió cero coincidencias. Los cambios no tocan rutas ni migraciones. La prueba anterior aplicó las 39 migraciones en una base nueva, confirmó que no quedaban pendientes y restauró datos ficticios en otra base.
- Main estaba limpio. El worktree de informes conserva sus 11 archivos y el worktree MCP conserva su modificación previa en el plan de staging. El candidato no incorpora commits de MCP. T072 y SC-010 siguen pendientes.
- Evidencia previa reutilizada: suites Go con y sin race, Staticcheck, vet, build y auditorías Go/Bun. Imagen local anterior de ~20 MB, arranque y HTTPS local verificados. La imagen a promover se construye y registra en la ventana autorizada. [Remediación verificada](../reviews/mvp-launch-readiness/pre-launch-remediation.md)

## Infraestructura y presupuesto

- Un Droplet básico x86-64, 1 vCPU, 1 GiB RAM y 25 GiB de disco, con 2 GiB de swap. Construir fuera del host. Compose asigna límites de memoria por un total de 778 MiB a PostgreSQL, app, worker, scheduler y Nginx. Medir memoria disponible, CPU, swap, disco y reinicios durante el ensayo de producción. [Droplets](https://www.digitalocean.com/pricing/droplets)
- `app.nonify.app` es el único host servido por Nginx y el origen canónico de sesiones, cupones y enlaces por correo. Configurar `nonify.app` como redirección HTTPS en Cloudflare hacia `https://app.nonify.app`, conservando ruta y query. Publicar el registro proxied de app, emitir certificado para app, usar Full (strict) y conservar DNS de correo de Resend. Preservar reglas existentes hasta autorizar los cambios. No publicar el host MCP. [Full (strict)](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full-strict/) · [Redirect Rules](https://developers.cloudflare.com/rules/url-forwarding/)
- El firewall del proveedor permite 80/443 al origen exclusivamente desde rangos vigentes de Cloudflare. Cargar esos mismos rangos en el archivo real-IP de Nginx con `real_ip_header CF-Connecting-IP;`. La aplicación confía solo en la IP fija de Nginx en la red interna. PostgreSQL y el backend carecen de puertos publicados. Acceso SSH por WireGuard con claves individuales de operadores, filtrado del puerto UDP de la VPN y SSH permitido solo por su interfaz y acceso de recuperación fuera de banda. Probar primero la VPN antes de retirar el acceso SSH transitorio. El panel web sigue protegido por autenticación, correo verificado y rol. Si el CEO exige VPN para `/admin` web, aplicar una regla de acceso en el borde y comprobar que las rutas de invitación y verificación siguen accesibles.
- Staging privado y opcional, vinculado a IP VPN con nombre, proyecto, bases, credenciales, rangos IP y volúmenes propios. Mantenerlo apagado si afecta recursos de producción. No condiciona este lanzamiento.

| Rubro | USD/mes |
|---|---:|
| Droplet básico | 6,00 |
| Backup semanal del Droplet, opcional dentro del tope | 1,20 |
| WireGuard autogestionado en el mismo VPS | 0,00 de licencia |
| Backup externo cifrado en almacenamiento existente autorizado | 0,00 de costo incremental si se confirma |
| Cloudflare y Resend | 0,00 sujetos a elegibilidad y cuota |

**Tope aprobado: USD 7,20/mes más impuestos.** Los USD 19/27 previos eran USD 6 de Droplet + USD 5 de Spaces + USD 8/16 de Tailscale Standard para uno/dos operadores, sin snapshot. WireGuard elimina el cargo por asiento y requiere gestionar claves, revocación y acceso de emergencia. Confirmar un destino privado externo existente, con retención y una restauración comprobada. Si no existe, el costo incremental indispensable propuesto es USD 5/mes por Spaces Standard, sujeto a autorización. Se puede prescindir del snapshot opcional para priorizar el respaldo externo. Resend Free limita a 100 envíos diarios. [WireGuard](https://www.wireguard.com/) · [Precios Spaces](https://www.digitalocean.com/pricing/spaces-object-storage) · [Backups DigitalOcean](https://www.digitalocean.com/products/backups) · [Tailscale Standard](https://tailscale.com/pricing) · [Resend](https://resend.com/pricing)

## Integración y entrega del artefacto

1. Con la autorización del CEO, volver a leer main remoto y comprobar que parte del mismo SHA. Integrar el candidato y el runbook sin agregar MCP. Si el árbol técnico cambia, volver a verificar el delta antes de etiquetar. Registrar el runbook en un commit propio durante la integración. Tras verificar el commit final de main, fijar la etiqueta con `git tag -a v0.1.0-rc.1 main -m "Nonify Core MVP RC 1"` y comprobar que el tag resuelve al mismo SHA.
2. En la máquina de build, verificar el SHA aprobado y construir desde un checkout limpio. El entorno de producción se entrega aparte. Conservar el archivo de imagen anterior y sus checksums fuera del Droplet.

```bash
set -euo pipefail
release=v0.1.0-rc.1
image=nonify-core:$release
test -z "$(git status --porcelain)"
git rev-parse HEAD
docker build --platform linux/amd64 -f docker/Dockerfile -t "$image" .
docker image inspect --format '{{.Id}} {{.Size}} {{.Config.User}}' "$image" > "$release.image.txt"
docker save "$image" | gzip > "$release.image.tar.gz"
git archive --format=tar.gz HEAD -- compose.production.yml docker/nginx.production.conf.template docker/scripts/postgres.sh > "$release.deploy.tar.gz"
sha256sum "$release.image.tar.gz" "$release.deploy.tar.gz" "$release.image.txt" > "$release.sha256"
```

Hacer la comprobación de checkout limpio antes de crear los artefactos. Registrar el SHA, versión, ID de imagen y checksums. Transferir los cuatro archivos por WireGuard al VPS después de autorizar. Usar un directorio de recepción y extraer la configuración a un directorio separado por versión para conservar el rollback.

```bash
set -euo pipefail
release=v0.1.0-rc.1
sha256sum -c "$release.sha256"
gzip -dc "$release.image.tar.gz" | docker load
docker image inspect --format '{{.Id}} {{.Size}} {{.Config.User}}' "nonify-core:$release" | diff - "$release.image.txt"
mkdir -p "/srv/nonify/releases/$release"
tar -xzf "$release.deploy.tar.gz" -C "/srv/nonify/releases/$release"
cd "/srv/nonify/releases/$release"
```

## Configuración y primer arranque

- [ ] Verificar antes del arranque `nproc`, `free -m`, `swapon --show`, `df -h`, Docker/Compose y acceso de recuperación. Establecer los 2 GiB de swap persistente mediante el procedimiento de aprovisionamiento del host. En swap activo, usar margen prudente para operaciones y evitar que staging compita.
- [ ] Crear directorio privado de configuración fuera del repositorio. Usar modo 0600 para archivos con secretos. Configurar claves por proveedor, sin copiar el .env de desarrollo. Si falta APP_KEY, generarla en una terminal privada con `docker run --rm nonify-core:v0.1.0-rc.1 key:generate --show` y guardarla antes de migrar. Preservarla en el respaldo de configuración.

```dotenv
# /srv/nonify/config/compose.env
NONIFY_IMAGE=nonify-core:v0.1.0-rc.1
NONIFY_HOST=app.nonify.app
NONIFY_APP_ENV_FILE=/srv/nonify/config/app.env
NONIFY_DB_ENV_FILE=/srv/nonify/config/db.env
NONIFY_TLS_DIR=/srv/nonify/config/tls
NONIFY_REAL_IP_CONF=/srv/nonify/config/real-ip.conf
```

En `db.env` definir `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`. En `app.env` definir `APP_NAME=Nonify`, `APP_KEY`, `APP_LOCALE=es`, `DATABASE_URL` con host `postgres:5432` y credenciales codificadas en URI, `MAIL_MAILER=resend`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` y `RESEND_API_KEY`. Configurar Cloudinary si se habilitan fotos persistentes. Nginx requiere `fullchain.pem` y `privkey.pem`. Compose fija modo producción, cookies Secure, sesiones persistentes y cola en PostgreSQL. Confirmar que la red por defecto `172.30.19.0/24` no se superpone. Si se cambia, actualizar subnet, rango dinámico e IP reservada del proxy en conjunto.

```bash
export NONIFY_COMPOSE_ENV=/srv/nonify/config/compose.env
export NONIFY_COMPOSE_PROJECT=nonify-prod
compose() {
  docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}
compose config --quiet
compose up -d --wait postgres
compose run --rm --no-deps app migrate --force
compose run --rm --no-deps app db:seed --force roles
compose up -d --wait
compose run --rm --no-deps app admin:bootstrap
compose ps
```

El comando admin es interactivo, crea un único administrador inicial y exige verificación de correo para abrir el panel. No ejecutar seeders demo. Mantener cerrado el onboarding comercial hasta terminar las comprobaciones.

## Backup y restauración

El script toma un dump lógico consistente con PostgreSQL 16. Conservar configuración, APP_KEY, ruta de certificados, referencias de medios y artefactos de release mediante almacenamiento cifrado separado. Los snapshots del VPS no sustituyen una restauración PostgreSQL comprobada.

```bash
# En el directorio activo de la versión, con NONIFY_COMPOSE_ENV y NONIFY_COMPOSE_PROJECT exportados.
# BACKUP_DIR es privado y existente. Utilizar credenciales S3 de alcance mínimo.
umask 077
stamp=$(date -u +%Y%m%dT%H%M%SZ)
archive="$BACKUP_DIR/nonify-$stamp.dump"
sh docker/scripts/postgres.sh backup "$archive"
age -r "$BACKUP_AGE_RECIPIENT" -o "$archive.age" "$archive"
aws --endpoint-url "$BACKUP_S3_ENDPOINT" s3 cp "$archive.age" "$BACKUP_S3_PREFIX/"
```

Automatizar diariamente el bloque de backup y alertar si falta el objeto más reciente. Definir la retención y los límites provisionales de pérdida y recuperación con el CEO. Custodiar la llave de descifrado fuera del VPS. Antes de admitir datos reales, descargar una copia del destino externo en entorno aislado y verificar que se puede leer y restaurar.

```bash
# En un proyecto desechable con entorno propio y un PostgreSQL 16 arrancado.
umask 077
aws --endpoint-url "$BACKUP_S3_ENDPOINT" s3 cp "$BACKUP_OBJECT_URI" ./verified.dump.age
age -d -i "$BACKUP_AGE_IDENTITY_FILE" -o ./verified.dump ./verified.dump.age
sh docker/scripts/postgres.sh restore ./verified.dump restore_acceptance
compose exec -T postgres sh -ec 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d restore_acceptance -c "select count(*) from users"'
```

Registrar recuentos y estados de un caso de prueba en origen y destino. Usar nombres nuevos para cada ensayo. Ante pérdida del VPS, levantar un host limpio, recuperar imagen, secretos y configuración, restaurar en una base nueva, comprobar datos y cambiar el destino de aplicación bajo autorización. Para operar desde una base restaurada, alinear DATABASE_URL y el nombre operativo de base que usa el archivo db.env para health y backup. Mantener los volúmenes anteriores y evitar sobreescrituras.

## Actualización y rollback

1. Construir el nuevo artefacto fuera del VPS. Verificar checksum, guardar versión, configuración, logs y referencia anterior. Mantener proyecto `nonify-prod` y volumen existentes.
2. Acordar ventana de mantenimiento, detener web y escritura de procesos y verificar un backup consistente externo. Desde el directorio de la versión activa, usar `compose stop nginx app worker scheduler` manteniendo PostgreSQL disponible. Crear y verificar la copia antes de migrar.
3. Seleccionar configuración y artefacto nuevos, usando el mismo proyecto y los valores aprobados. Ejecutar `compose run --rm --no-deps app migrate --force`, después `compose up -d --wait`. Revisar `compose ps` y `compose logs --since=10m app worker scheduler nginx` evitando divulgar datos.
4. Si falla y el esquema sigue siendo compatible, volver al directorio y referencia de la versión anterior y ejecutar `compose up -d --wait`. El primer despliegue carece de versión previa. Mantenerlo cerrado si falla. Ante fallos de esquema o corrupción, conservar la base actual y restaurar la última copia comprobada en una base separada. Conciliar escrituras posteriores antes del cambio de destino. No ejecutar comandos que borren volúmenes ni bases.

## Comprobación breve y apertura

| Responsable | Verificación antes de incorporar clientes |
|---|---|
| Operaciones | `curl -fsS https://app.nonify.app/up`, redirección y TLS correctos, `/mcp` en 404, conectividad DB y persistencia tras recrear app, DB sin puerto público, SSH disponible por VPN. Verificar registro del origen y proxy, y confirmar que Cloudflare no cachea rutas privadas. |
| Operaciones | `docker stats --no-stream`, `free -m`, `swapon --show`, `df -h`, `vmstat 1 5` y revisión de eventos OOM. Comprobar salud después de un canje y un backup. Mantener staging apagado. Si no hay margen estable, detener la apertura y decidir ampliación. |
| QA y operaciones | Con organización, comercio y cuentas de prueba, verificar invitación por Resend, login y cookies, verificación del administrador y recuperación de contraseña. Confirmar recepción y operación de worker/scheduler. |
| QA y comercial | Aprobar un alta asistida, publicar una oferta compartida, emitir y canjear un cupón de prueba, comprobar rechazo de repetición, suspender acceso de prueba y registrar una transferencia ficticia bajo control de contabilidad. Revisar móvil. |
| Operaciones | Confirmar descarga y restauración del backup externo, alertas y persona de guardia. Registrar SHA/imagen, hora, operadores y resultados. Avisar a comercial para apertura solo tras pasar todos los controles. |

El registro web exige invitación válida. El enlace de padrón genera una solicitud pendiente con aprobación y la landing solo recibe leads. Compartir enlaces únicamente en el alta asistida y mantener los leads sin aprobación automática. Operar la suspensión individual desde membresías y el corte de una organización desde la suspensión de suscripción. Los comercios pasan por alta asistida y moderación. Ofrecer catálogo compartido, sin prometer exclusividad ni MCP. Cobrar por transferencia, conciliar cada referencia y emitir el comprobante externamente. Escalar incidencias por un canal directo y conservar una bitácora con datos mínimos. El piloto puede comenzar con una primera organización y comercio tras aprobación. La incorporación de dos empresas piloto y SERINSMAQ Lavadero sigue siendo criterio del MVP 001.

## Pendientes y autorización única

- **CEO y comercial:** aprobar condiciones de contratación, alcance del catálogo compartido, cuentas y comercios iniciales, responsables de soporte y acceso, presupuesto y criterio de ampliación. Acordar política de mora, suspensión y cancelación.
- **Asesoría legal:** revisar términos, privacidad, responsabilidades entre Dployar, organizaciones y comercios, tratamiento y retención de padrones y forma de gestionar solicitudes de datos e incidentes. Confirmar acuerdos antes de cargar información real.
- **Contador:** aprobar circuito fiscal, emisión externa, conciliación bancaria y respaldo de comprobantes. El registro interno sirve para la conciliación.
- **Operaciones:** fecha, operador, cuentas de proveedor y mecanismo de acceso a credenciales fuera del chat. Confirmar titularidad del dominio, remitente verificado, destino externo cifrado y retención.

**Autorización vigente:** el CEO autorizó integración, publicación de main y tag, y operaciones de producción dentro del tope indicado. Cualquier gasto adicional requiere aprobación expresa. Mantener la apertura a clientes reales condicionada a las comprobaciones operativas y a la conformidad comercial, legal, fiscal y de privacidad. MCP permanece fuera del lanzamiento.
