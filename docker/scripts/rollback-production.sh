#!/bin/sh
# Rollback operado manualmente en el VPS. Restaura la configuración anterior a
# la última ejecución de deploy-production.sh y levanta la versión previa.
# No elimina volúmenes ni modifica datos; el rollback de esquema requiere el
# procedimiento de restauración documentado.
set -eu
umask 077

: "${NONIFY_COMPOSE_ENV:?exportá NONIFY_COMPOSE_ENV con el archivo compose.env}"
: "${NONIFY_COMPOSE_PROJECT:?exportá NONIFY_COMPOSE_PROJECT}"

previous_config="${NONIFY_COMPOSE_ENV}.previous"
[ -f "$previous_config" ] || { echo "No hay configuración previa en $previous_config" >&2; exit 66; }

compose() {
    docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}

compose_ref() {
    image_ref=$1
    shift
    NONIFY_IMAGE="$image_ref" docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}

previous_ref=$(sed -n 's/^NONIFY_IMAGE=//p' "$previous_config" | head -n 1)
[ -n "$previous_ref" ] || { echo 'La configuración previa no define NONIFY_IMAGE.' >&2; exit 65; }
case "$previous_ref" in
    *:latest|*:latest@*) echo 'La configuración previa usa latest; rollback bloqueado.' >&2; exit 65 ;;
esac

compose_ref "$previous_ref" config --quiet
temporary=$(mktemp "${NONIFY_COMPOSE_ENV}.XXXXXX")
cp -p "$previous_config" "$temporary"
mv "$temporary" "$NONIFY_COMPOSE_ENV"
compose config --quiet
compose_ref "$previous_ref" up -d --wait app worker scheduler nginx
compose_ref "$previous_ref" exec -T app wget -q -O /dev/null http://127.0.0.1:8000/up

host=$(sed -n 's/^NONIFY_HOST=//p' "$NONIFY_COMPOSE_ENV" | head -n 1)
if [ -n "$host" ] && command -v curl >/dev/null 2>&1; then
    curl -fsS --max-time 15 "https://${host}/up" >/dev/null
fi

compose_ref "$previous_ref" ps
echo "Rollback OK: ${previous_ref}"
