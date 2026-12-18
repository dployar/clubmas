#!/bin/sh
# Backup y restauración mediante conexión directa a Neon (sin pooler -pooler).
# Ejecutar desde la raíz del repositorio. El cliente PostgreSQL corre en un
# contenedor efímero: no se levanta ni se conserva una base local en el VPS.
set -eu
umask 077

: "${NONIFY_DIRECT_DATABASE_URL:?definí NONIFY_DIRECT_DATABASE_URL con la conexión directa a Neon}"

case "$NONIFY_DIRECT_DATABASE_URL" in
    postgres://*|postgresql://*) ;;
    *) echo 'NONIFY_DIRECT_DATABASE_URL debe ser una URL de PostgreSQL.' >&2; exit 64 ;;
esac
case "$NONIFY_DIRECT_DATABASE_URL" in
    *-pooler*)
        echo 'Usá la conexión directa de Neon (sin -pooler) para migraciones y respaldos.' >&2
        exit 64
        ;;
esac

client_image=postgres:18-alpine

case "${1:-}" in
    backup)
        [ "$#" -eq 2 ] || exit 64
        destination=$2
        temporary="${destination}.partial.$$"
        trap 'rm -f "$temporary"' EXIT HUP INT TERM
        docker run --rm -e NONIFY_DIRECT_DATABASE_URL "$client_image" sh -ec \
            'exec pg_dump --format=custom --no-owner --no-privileges --dbname="$NONIFY_DIRECT_DATABASE_URL"' > "$temporary"
        test -s "$temporary"
        chmod 600 "$temporary"
        ln -- "$temporary" "$destination"
        unlink "$temporary"
        trap - EXIT HUP INT TERM
        ;;
    restore)
        [ "$#" -eq 2 ] || exit 64
        archive=$2
        : "${NONIFY_RESTORE_DATABASE_URL:?definí NONIFY_RESTORE_DATABASE_URL apuntando a una base Directa restore_* en Neon}"
        test -s "$archive" || exit 64
        case "$NONIFY_RESTORE_DATABASE_URL" in
            postgres://*|postgresql://*) ;;
            *) echo 'NONIFY_RESTORE_DATABASE_URL debe ser una URL de PostgreSQL.' >&2; exit 64 ;;
        esac
        case "$NONIFY_RESTORE_DATABASE_URL" in
            *-pooler*)
                echo 'La restauración debe usar una conexión directa de Neon (sin -pooler).' >&2
                exit 64
                ;;
            *"/restore_"*) ;;
            *)
                echo 'Usá una base nueva llamada restore_* como destino de restauración.' >&2
                exit 64
                ;;
        esac
        if [ "$NONIFY_RESTORE_DATABASE_URL" = "$NONIFY_DIRECT_DATABASE_URL" ]; then
            echo 'El destino de restauración no puede ser la base de producción.' >&2
            exit 64
        fi
        docker run --rm -i "$client_image" pg_restore --list < "$archive" >/dev/null
        docker run --rm -i -e NONIFY_RESTORE_DATABASE_URL "$client_image" sh -ec \
            'exec pg_restore --exit-on-error --single-transaction --no-owner --no-privileges --dbname="$NONIFY_RESTORE_DATABASE_URL"' < "$archive"
        ;;
    *)
        echo 'Usage: sh docker/scripts/postgres.sh backup ARCHIVE | restore ARCHIVE' >&2
        echo '  backup usa NONIFY_DIRECT_DATABASE_URL; restore usa NONIFY_RESTORE_DATABASE_URL (restore_*).' >&2
        exit 64
        ;;
esac
