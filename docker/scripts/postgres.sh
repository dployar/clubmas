#!/bin/sh
# Run from the repository root. Use the same project and env file as Compose.
set -eu
: "${NONIFY_COMPOSE_ENV:?set the Compose environment file}"
: "${NONIFY_COMPOSE_PROJECT:?set the Compose project name}"

compose() {
    docker compose --env-file "$NONIFY_COMPOSE_ENV" -p "$NONIFY_COMPOSE_PROJECT" -f compose.production.yml "$@"
}

case "${1:-}" in
    backup)
        [ "$#" -eq 2 ] || exit 64
        destination=$2
        temporary=$(mktemp "${destination}.partial.XXXXXX")
        compose exec -T postgres sh -ec \
            'exec pg_dump --format=custom --no-owner --no-privileges -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > "$temporary"
        test -s "$temporary"
        ln -- "$temporary" "$destination"
        unlink "$temporary"
        ;;
    restore)
        [ "$#" -eq 3 ] || exit 64
        archive=$2
        target=$3
        # createdb fails if the target exists. The configured application DB is forbidden.
        case "$target" in
            restore_*) ;;
            *) echo 'Use a new database named restore_*.' >&2; exit 64 ;;
        esac
        case "$target" in
            *[!a-z0-9_]*) echo 'Invalid restore database name.' >&2; exit 64 ;;
        esac
        [ "${#target}" -le 63 ] && test -s "$archive" || exit 64
        compose exec -T postgres sh -ec '
            test "$1" != "$POSTGRES_DB"
            pg_restore --list >/dev/null
        ' sh "$target" < "$archive"
        compose exec -T postgres sh -ec '
            test "$1" != "$POSTGRES_DB"
            createdb -U "$POSTGRES_USER" "$1"
            exec pg_restore --exit-on-error --single-transaction --no-owner --no-privileges -U "$POSTGRES_USER" -d "$1"
        ' sh "$target" < "$archive"
        ;;
    *)
        echo 'Usage: sh docker/scripts/postgres.sh backup ARCHIVE | restore ARCHIVE restore_NAME' >&2
        exit 64
        ;;
esac
