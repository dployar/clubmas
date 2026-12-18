#!/bin/sh
# Despliegue operado manualmente en el VPS, desde la raíz del repositorio y por VPN.
# No construye imágenes: descarga un digest inmutable desde GHCR y actualiza el
# servicio usando Compose. Las migraciones usan la conexión directa a Neon.
set -eu
umask 077

usage() {
    echo 'Uso: sh docker/scripts/deploy-production.sh MANIFEST [--backup ARCHIVE]' >&2
    exit 64
}

[ "$#" -ge 1 ] || usage
manifest=$1
shift
backup_archive=""
while [ "$#" -gt 0 ]; do
    case "$1" in
        --backup)
            [ "$#" -ge 2 ] || usage
            backup_archive=$2
            shift 2
            ;;
        *)
            usage
            ;;
    esac
done

[ -f "$manifest" ] || { echo "No existe el manifiesto: $manifest" >&2; exit 66; }
: "${NONIFY_COMPOSE_ENV:?exportá NONIFY_COMPOSE_ENV con el archivo compose.env}"
: "${NONIFY_COMPOSE_PROJECT:?exportá NONIFY_COMPOSE_PROJECT}"
[ -f "$NONIFY_COMPOSE_ENV" ] || { echo "No existe $NONIFY_COMPOSE_ENV" >&2; exit 66; }

manifest_value() {
    sed -n "s/^$1=//p" "$manifest" | head -n 1
}

image=$(manifest_value image)
ref=$(manifest_value ref)
digest=$(manifest_value digest)
version=$(manifest_value version)
commit=$(manifest_value commit)

[ "$image" = "ghcr.io/dployar/clubmas" ] || { echo 'Imagen no autorizada.' >&2; exit 65; }
case "$ref" in
    ghcr.io/dployar/clubmas@sha256:*) ;;
    *) echo 'El manifiesto debe fijar la imagen por digest inmutable.' >&2; exit 65 ;;
esac
case "$ref" in
    *:latest|*:latest@*) echo 'latest está prohibido como referencia de despliegue.' >&2; exit 65 ;;
esac
printf '%s' "$digest" | grep -Eq '^sha256:[0-9a-f]{64}$' || { echo 'Digest inválido.' >&2; exit 65; }
[ "$ref" = "$image@$digest" ] || { echo 'La referencia y el digest no coinciden.' >&2; exit 65; }

compose() {
    docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}

compose_ref() {
    image_ref=$1
    shift
    NONIFY_IMAGE="$image_ref" docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}

compose config --quiet || { echo 'La configuración actual de Compose no es válida.' >&2; exit 78; }
compose_ref "$ref" config --quiet || { echo 'La configuración con la nueva imagen no es válida.' >&2; exit 78; }

if [ -n "${GHCR_READ_TOKEN:-}" ]; then
    : "${GHCR_USERNAME:?definí GHCR_USERNAME junto a GHCR_READ_TOKEN}"
    printf '%s' "$GHCR_READ_TOKEN" | docker login ghcr.io -u "$GHCR_USERNAME" --password-stdin >/dev/null
fi

docker pull "$ref"
if ! docker image inspect --format '{{json .RepoDigests}}' "$ref" | grep -q "@$digest"; then
    echo 'La imagen descargada no coincide con el digest aprobado.' >&2
    exit 1
fi

: "${NONIFY_MIGRATION_ENV_FILE:?definí NONIFY_MIGRATION_ENV_FILE para migrar y respaldar}"
[ -f "$NONIFY_MIGRATION_ENV_FILE" ] || { echo "No existe $NONIFY_MIGRATION_ENV_FILE" >&2; exit 66; }

env_file_value() {
    sed -n "s/^[[:space:]]*\(export[[:space:]][[:space:]]*\)\{0,1\}$1=//p" "$NONIFY_MIGRATION_ENV_FILE" |
        head -n 1 | tr -d '\r' | sed 's/^[[:space:]]*//; s/[[:space:]]*$//'
}

strip_quotes() {
    value=$1
    value=${value#\"}
    value=${value%\"}
    value=${value#\'}
    value=${value%\'}
    printf '%s' "$value"
}

direct_url=$(strip_quotes "$(env_file_value DATABASE_DIRECT_URL)")
if [ -z "$direct_url" ]; then
    direct_url=$(strip_quotes "$(env_file_value NONIFY_DIRECT_DATABASE_URL)")
fi
[ -n "$direct_url" ] || { echo 'Falta DATABASE_DIRECT_URL (o NONIFY_DIRECT_DATABASE_URL) en el entorno de migración.' >&2; exit 65; }
case "$direct_url" in
    postgres://*|postgresql://*) ;;
    *) echo 'DATABASE_DIRECT_URL debe ser una URL de PostgreSQL.' >&2; exit 65 ;;
esac
case "$direct_url" in
    *-pooler*)
        echo 'Las migraciones y respaldos requieren la conexión directa de Neon (sin -pooler).' >&2
        exit 65
        ;;
esac

if [ -n "$backup_archive" ]; then
    DATABASE_DIRECT_URL="$direct_url" sh docker/scripts/postgres.sh backup "$backup_archive"
fi

previous_config="${NONIFY_COMPOSE_ENV}.previous"
cp -p "$NONIFY_COMPOSE_ENV" "$previous_config"
previous_ref=$(sed -n 's/^NONIFY_IMAGE=//p' "$previous_config" | head -n 1)

update_compose_env() {
    new_ref=$1
    temporary=$(mktemp "${NONIFY_COMPOSE_ENV}.XXXXXX")
    awk -v ref="$new_ref" '
        BEGIN { updated = 0 }
        /^NONIFY_IMAGE=/ { print "NONIFY_IMAGE=" ref; updated = 1; next }
        { print }
        END { if (!updated) print "NONIFY_IMAGE=" ref }
    ' "$NONIFY_COMPOSE_ENV" > "$temporary"
    chmod 600 "$temporary"
    mv "$temporary" "$NONIFY_COMPOSE_ENV"
}

wait_for_url() {
    url=$1
    timeout=$2
    start=$(date +%s)
    while :; do
        if curl -fsS --max-time 5 -o /dev/null "$url" 2>/dev/null; then
            return 0
        fi
        now=$(date +%s)
        [ $((now - start)) -lt "$timeout" ] || return 1
        sleep 2
    done
}

reload_nginx() {
    compose_ref "$1" exec -T nginx nginx -t >/dev/null 2>&1 || return 1
    compose_ref "$1" exec -T nginx nginx -s reload >/dev/null 2>&1 || return 1
    # Verifica conectividad real Nginx -> app (no solo el proceso).
    compose_ref "$1" exec -T nginx wget -q -O /dev/null http://app:8000/up 2>/dev/null
}

rollback_deploy() {
    echo 'Despliegue fallido; restaurando la configuración anterior...' >&2
    cp -p "$previous_config" "$NONIFY_COMPOSE_ENV"
    if [ -n "$previous_ref" ]; then
        if ! compose_ref "$previous_ref" up -d --wait --wait-timeout 120 app worker scheduler nginx >/dev/null 2>&1; then
            echo 'Atención: no se pudo volver a levantar la versión anterior automáticamente.' >&2
        elif ! reload_nginx "$previous_ref"; then
            echo 'Atención: la versión anterior arrancó, pero Nginx no pudo validarse/recargarse.' >&2
        fi
    fi
    exit 1
}

update_compose_env "$ref"

if ! (
    export DATABASE_URL="$direct_url"
    compose_ref "$ref" run --rm --no-deps -e DATABASE_URL app migrate --force
); then
    rollback_deploy
fi

deploy_started=$(date +%s)

if ! compose_ref "$ref" up -d --wait --wait-timeout 120 app worker scheduler nginx; then
    rollback_deploy
fi

if ! compose_ref "$ref" exec -T app wget -q -O /dev/null http://127.0.0.1:8000/up; then
    rollback_deploy
fi

# Tras recrear la app su IP interna cambia. Nginx debe validar la nueva
# configuración, recargarse y alcanzar el upstream antes de exponer tráfico.
if ! reload_nginx "$ref"; then
    rollback_deploy
fi

host=$(sed -n 's/^NONIFY_HOST=//p' "$NONIFY_COMPOSE_ENV" | head -n 1)
if [ -n "$host" ] && command -v curl >/dev/null 2>&1; then
    for path in /up / /login; do
        if ! wait_for_url "https://${host}${path}" 60; then
            rollback_deploy
        fi
    done
fi

echo "Despliegue verificado en $(( $(date +%s) - deploy_started ))s"

compose_ref "$ref" ps
echo "Despliegue OK: ${version:-sin-versión} commit=${commit:-desconocido} digest=${digest}"
