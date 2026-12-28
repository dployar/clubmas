#!/usr/bin/env bash
# Prueba de restauración aislada en equipo operador con clave privada age.
# No debe ejecutarse en el Droplet de producción: la clave privada no vive allí.
set -Eeuo pipefail
umask 077

ARCHIVE="${1:-}"
MANIFEST="${2:-}"
AGE_KEY_FILE="${AGE_KEY_FILE:-$HOME/.config/nonify/age.key}"
AGE_BIN="${AGE_BIN:-age}"
PG_RESTORE_BIN="${PG_RESTORE_BIN:-/usr/lib/postgresql/18/bin/pg_restore}"
RESTORE_CONN="${RESTORE_CONN:-}"
DEST_DB="${DEST_DB:-}"

fail() { printf 'FAIL %s\n' "$*" >&2; exit 1; }
[[ -n "$ARCHIVE" && -s "$ARCHIVE" ]] || fail "uso: restore-verify.sh ARCHIVE.age MANIFEST"
[[ -n "$MANIFEST" && -s "$MANIFEST" ]] || fail "falta manifiesto"
[[ -r "$AGE_KEY_FILE" ]] || fail "clave age privada no legible"
[[ "$(stat -c '%a' "$AGE_KEY_FILE")" == "600" || "$(stat -c '%a' "$AGE_KEY_FILE")" == "400" ]] || fail "clave age debe tener permisos 600/400"

expected_enc="$(sed -n 's/^encrypted_sha256=//p' "$MANIFEST" | head -1)"
actual_enc="$(sha256sum "$ARCHIVE" | awk '{print $1}')"
[[ -n "$expected_enc" && "$actual_enc" == "$expected_enc" ]] || fail "hash cifrado no coincide"
expected_plain="$(sed -n 's/^plaintext_sha256=//p' "$MANIFEST" | head -1)"
[[ -n "$expected_plain" ]] || fail "manifiesto sin plaintext_sha256"

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/nonify-restore.XXXXXX")"
chmod 700 "$TMP_DIR"
DUMP="${TMP_DIR}/restore.dump"
cleanup() {
    if [[ -f "$DUMP" ]]; then shred -u "$DUMP" 2>/dev/null || rm -f "$DUMP"; fi
    rm -rf "$TMP_DIR"
}
trap cleanup EXIT

"$AGE_BIN" --decrypt --identity "$AGE_KEY_FILE" --output "$DUMP" "$ARCHIVE"
actual_plain="$(sha256sum "$DUMP" | awk '{print $1}')"
[[ "$actual_plain" == "$expected_plain" ]] || fail "hash plaintext no coincide"
if command -v "$PG_RESTORE_BIN" >/dev/null 2>&1; then
    "$PG_RESTORE_BIN" --list "$DUMP" >/dev/null || fail "pg_restore --list falló"
fi

if [[ -n "$RESTORE_CONN" ]]; then
    [[ -n "$DEST_DB" && "$DEST_DB" == restore_* ]] || fail "DEST_DB debe llamarse restore_*"
    [[ "$RESTORE_CONN" != *-pooler* ]] || fail "restauración requiere conexión directa"
    PGPASSFILE="${PGPASSFILE:-$HOME/.pgpass}" "$PG_RESTORE_BIN" --exit-on-error --single-transaction --no-owner --no-privileges --dbname="${RESTORE_CONN%/}/${DEST_DB}" "$DUMP" || fail "pg_restore falló"
    printf 'RESTORE_OK db=%s\n' "$DEST_DB"
fi

printf 'VERIFY_OK encrypted_sha256=%s plaintext_sha256=%s\n' "$actual_enc" "$actual_plain"
