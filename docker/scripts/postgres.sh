#!/bin/sh
# Backup y restauración mediante conexión directa a Neon (sin pooler -pooler).
# Ejecutar desde la raíz del repositorio. El cliente PostgreSQL corre en un
# contenedor efímero: no se levanta ni se conserva una base local en el VPS.
#
# Variables:
#   DATABASE_DIRECT_URL (canónica) o NONIFY_DIRECT_DATABASE_URL (alias legado):
#     conexión directa de administrador para pg_dump y para crear/restaurar.
#   NONIFY_RESTORE_DATABASE_URL (opcional):
#     URL directa de una base restore_* ya creada para restaurar sin target.
#   NONIFY_PG_CLIENT_IMAGE (opcional): imagen cliente (por defecto postgres:18-alpine).
set -eu
umask 077

direct_url="${DATABASE_DIRECT_URL:-${NONIFY_DIRECT_DATABASE_URL:-}}"
if [ -z "$direct_url" ]; then
    echo 'Definí DATABASE_DIRECT_URL (o NONIFY_DIRECT_DATABASE_URL) con la conexión directa a Neon.' >&2
    exit 64
fi

case "$direct_url" in
    postgres://*|postgresql://*) ;;
    *) echo 'DATABASE_DIRECT_URL debe ser una URL de PostgreSQL.' >&2; exit 64 ;;
esac
case "$direct_url" in
    *-pooler*)
        echo 'Usá la conexión directa de Neon (sin -pooler) para migraciones y respaldos.' >&2
        exit 64
        ;;
esac

client_image="${NONIFY_PG_CLIENT_IMAGE:-postgres:18-alpine}"

database_name_from_url() {
    rest=${1#*://}
    case "$rest" in
        */*) path=${rest#*/} ;;
        *) return 1 ;;
    esac
    path=${path%%\?*}
    path=${path%%/*}
    [ -n "$path" ] || return 1
    printf '%s' "$path"
}

case "${1:-}" in
    backup)
        [ "$#" -eq 2 ] || exit 64
        destination=$2
        temporary="${destination}.partial.$$"
        trap 'rm -f "$temporary"' EXIT HUP INT TERM
        (
            export DATABASE_DIRECT_URL="$direct_url"
            docker run --rm -e DATABASE_DIRECT_URL "$client_image" sh -ec \
                'exec pg_dump --format=custom --no-owner --no-privileges --dbname="$DATABASE_DIRECT_URL"'
        ) > "$temporary"
        test -s "$temporary"
        chmod 600 "$temporary"
        ln -- "$temporary" "$destination"
        unlink "$temporary"
        trap - EXIT HUP INT TERM
        ;;
    restore)
        case "$#" in
            2)
                archive=$2
                restore_url="${NONIFY_RESTORE_DATABASE_URL:-}"
                if [ -z "$restore_url" ]; then
                    echo 'Usá restore ARCHIVE restore_NAME o definí NONIFY_RESTORE_DATABASE_URL apuntando a una base Directa restore_* en Neon.' >&2
                    exit 64
                fi
                test -s "$archive" || exit 64
                case "$restore_url" in
                    postgres://*|postgresql://*) ;;
                    *) echo 'NONIFY_RESTORE_DATABASE_URL debe ser una URL de PostgreSQL.' >&2; exit 64 ;;
                esac
                case "$restore_url" in
                    *-pooler*)
                        echo 'La restauración debe usar una conexión directa de Neon (sin -pooler).' >&2
                        exit 64
                        ;;
                esac
                restore_db=$(database_name_from_url "$restore_url" || true)
                case "$restore_db" in
                    restore_*) ;;
                    *)
                        echo 'Usá una base nueva llamada restore_* como destino de restauración.' >&2
                        exit 64
                        ;;
                esac
                direct_db=$(database_name_from_url "$direct_url" || true)
                if [ "$restore_url" = "$direct_url" ] || { [ -n "$direct_db" ] && [ "$restore_db" = "$direct_db" ]; }; then
                    echo 'El destino de restauración no puede ser la base de producción.' >&2
                    exit 64
                fi
                docker run --rm -i "$client_image" sh -ec 'pg_restore --list >/dev/null' < "$archive"
                (
                    export NONIFY_RESTORE_DATABASE_URL="$restore_url"
                    docker run --rm -i -e NONIFY_RESTORE_DATABASE_URL "$client_image" sh -ec \
                        'exec pg_restore --exit-on-error --single-transaction --no-owner --no-privileges --dbname="$NONIFY_RESTORE_DATABASE_URL"'
                ) < "$archive"
                ;;
            3)
                archive=$2
                target=$3
                test -s "$archive" || exit 64
                # Never restore over the application database. Use a new restore_* name.
                case "$target" in
                    restore_*) ;;
                    *) echo 'Usá una base nueva llamada restore_* como destino de restauración.' >&2; exit 64 ;;
                esac
                case "$target" in
                    *[!a-z0-9_]*) echo 'Nombre de base restore_* inválido.' >&2; exit 64 ;;
                esac
                [ "${#target}" -le 63 ] || exit 64
                docker run --rm -i "$client_image" sh -ec 'pg_restore --list >/dev/null' < "$archive"
                (
                    export DATABASE_DIRECT_URL="$direct_url"
                    export TARGET_DB="$target"
                    docker run --rm -e DATABASE_DIRECT_URL -e TARGET_DB "$client_image" sh -ec '
                        test "$TARGET_DB" != "$(psql "$DATABASE_DIRECT_URL" -tAc "select current_database()")"
                        psql "$DATABASE_DIRECT_URL" -v ON_ERROR_STOP=1 -c "create database \"$TARGET_DB\""
                    '
                    docker run --rm -i -e DATABASE_DIRECT_URL -e TARGET_DB "$client_image" sh -ec '
                        case "$DATABASE_DIRECT_URL" in
                            *\?*) base=${DATABASE_DIRECT_URL%%\?*}; query="?${DATABASE_DIRECT_URL#*\?}" ;;
                            *) base=$DATABASE_DIRECT_URL; query= ;;
                        esac
                        exec pg_restore --exit-on-error --single-transaction --no-owner --no-privileges \
                            --dbname="${base%/*}/$TARGET_DB$query"
                    ' < "$archive"
                )
                ;;
            *)
                exit 64
                ;;
        esac
        ;;
    *)
        echo 'Usage: sh docker/scripts/postgres.sh backup ARCHIVE | restore ARCHIVE [restore_NAME]' >&2
        echo '  backup usa DATABASE_DIRECT_URL; restore acepta target restore_* o NONIFY_RESTORE_DATABASE_URL.' >&2
        exit 64
        ;;
esac
