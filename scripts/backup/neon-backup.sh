#!/bin/sh
# Backup cifrado de la base productiva de Neon.
#
# Requisitos:
#   DATABASE_DIRECT_URL  Conexión directa (sin -pooler)
#   AGE_RECIPIENT        Destinatario age (o AGE_KEY_FILE para derivarlo)
#   BACKUP_DIR           Destino externo autorizado, fuera del repositorio
#
# Opcionales:
#   RETENTION_DAYS=0     Por defecto no se elimina nada
#   RETENTION_APPLY=0    Con 1 y RETENTION_DAYS>0 elimina backups antiguos
#   VERIFY=1             Descifra y compara el hash del contenido
#
# No almacena backups en GitHub. No toca la base productiva.
set -eu
umask 077

: "${DATABASE_DIRECT_URL:?definí DATABASE_DIRECT_URL (conexión directa)}"
: "${BACKUP_DIR:?definí BACKUP_DIR (destino externo autorizado)}"
case "$DATABASE_DIRECT_URL" in
    *-pooler*) echo 'Se requiere la conexión directa (sin -pooler).' >&2; exit 65 ;;
esac

if [ -z "${AGE_RECIPIENT:-}" ] && [ -n "${AGE_KEY_FILE:-}" ]; then
    AGE_RECIPIENT=$(age-keygen -y "$AGE_KEY_FILE")
fi
[ -n "${AGE_RECIPIENT:-}" ] || { echo 'Definí AGE_RECIPIENT o AGE_KEY_FILE.' >&2; exit 65; }

case "$BACKUP_DIR" in
    "$(git rev-parse --show-toplevel 2>/dev/null)"|"$(git rev-parse --show-toplevel 2>/dev/null)"/*)
        echo 'BACKUP_DIR no puede estar dentro del repositorio Git.' >&2; exit 65 ;;
esac

mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
ARCHIVE="$BACKUP_DIR/nonify-prod-$STAMP.dump"

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
sh "$SCRIPT_DIR/../../docker/scripts/postgres.sh" backup "$ARCHIVE"
[ -s "$ARCHIVE" ] || { echo 'Backup vacío.' >&2; exit 1; }

PLAIN_SHA=$(sha256sum "$ARCHIVE" | cut -d' ' -f1)
age -r "$AGE_RECIPIENT" -o "$ARCHIVE.age" "$ARCHIVE"
chmod 600 "$ARCHIVE.age"
ENC_SHA=$(sha256sum "$ARCHIVE.age" | cut -d' ' -f1)
{
    echo "created_at=$STAMP"
    echo "source=neon-direct"
    echo "plaintext_sha256=$PLAIN_SHA"
    echo "encrypted_sha256=$ENC_SHA"
    echo "recipient=$AGE_RECIPIENT"
} > "$ARCHIVE.age.manifest"
chmod 600 "$ARCHIVE.age.manifest"
shred -u "$ARCHIVE" 2>/dev/null || rm -f "$ARCHIVE"

if [ "${VERIFY:-0}" = "1" ]; then
    TMP=$(mktemp)
    age -d -i "${AGE_KEY_FILE:?VERIFY requiere AGE_KEY_FILE}" -o "$TMP" "$ARCHIVE.age"
    ACTUAL=$(sha256sum "$TMP" | cut -d' ' -f1)
    shred -u "$TMP" 2>/dev/null || rm -f "$TMP"
    [ "$ACTUAL" = "$PLAIN_SHA" ] || { echo 'Verificación de hash fallida.' >&2; exit 1; }
    echo 'VERIFY_OK'
fi

if [ "${RETENTION_DAYS:-0}" -gt 0 ] 2>/dev/null; then
    CANDIDATES=$(find "$BACKUP_DIR" -maxdepth 1 -name 'nonify-prod-*.dump.age' -type f -mtime "+$RETENTION_DAYS" | sort)
    if [ -n "$CANDIDATES" ]; then
        if [ "${RETENTION_APPLY:-0}" = "1" ]; then
            printf '%s\n' "$CANDIDATES" | while IFS= read -r f; do rm -f -- "$f" "$f.manifest"; done
            echo "RETENTION_APPLIED"
        else
            printf '%s\n' "$CANDIDATES"
            echo 'Candidatos a retención; definir RETENTION_APPLY=1 para eliminarlos.'
        fi
    fi
fi

echo "BACKUP_OK=$ARCHIVE.age"
