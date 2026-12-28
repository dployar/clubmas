#!/usr/bin/env bash
# Verificación independiente del proceso de respaldo. Inspecciona artefactos y
# destino remoto; no confía en un marcador escrito por el propio backup.
# Devuelve 0 solo si todos los chequeos aplicables pasan.
set -Eeuo pipefail
umask 077

ENV_FILE="${ENV_FILE:-/etc/nonify-backup/backup.env}"
if [[ -r "$ENV_FILE" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "$ENV_FILE"
    set +a
fi

BACKUP_DIR="${BACKUP_DIR:-/var/lib/nonify-backup}"
STATUS_FILE="${STATUS_FILE:-/var/lib/nonify-backup/health-status.json}"
MAX_AGE_HOURS="${MAX_AGE_HOURS:-36}"
MIN_FREE_MB="${MIN_FREE_MB:-512}"
EXTERNAL_REMOTE="${EXTERNAL_REMOTE:-}"
RESTORE_MARKER="${RESTORE_MARKER:-/var/lib/nonify-backup/last-restore-ok}"
RESTORE_MAX_AGE_DAYS="${RESTORE_MAX_AGE_DAYS:-35}"
HEALTHCHECK_URL="${HEALTHCHECK_URL:-}"
HEALTHCHECK_TOKEN_FILE="${HEALTHCHECK_TOKEN_FILE:-/etc/nonify-backup/healthcheck.token}"

checks=()
failures=()
check() {
    local name="$1"
    local ok="$2"
    local detail="${3:-}"
    checks+=("$(printf '{"name":"%s","ok":%s,"detail":"%s"}' "$name" "$ok" "$detail")")
    if [[ "$ok" != "true" ]]; then
        failures+=("${name}:${detail}")
    fi
}

escape() {
    printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'
}

write_status() {
    local ok="$1"
    local dir
    dir="$(dirname "$STATUS_FILE")"
    mkdir -p "$dir"
    local tmp="${STATUS_FILE}.tmp.$$"
    {
        printf '{"ok":%s,"checked_at":"%s","backup_dir":"%s","checks":[' "$ok" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$(escape "$BACKUP_DIR")"
        local i=0
        for item in "${checks[@]}"; do
            (( i > 0 )) && printf ','
            printf '%s' "$item"
            i=$((i + 1))
        done
        printf ']}\n'
    } > "$tmp"
    chmod 600 "$tmp"
    mv -f "$tmp" "$STATUS_FILE"
}

# 1. Debe existir un backup cifrado reciente.
newest=""
if [[ -d "$BACKUP_DIR" ]]; then
    newest="$(find "$BACKUP_DIR" -maxdepth 1 -type f -name 'nonify-prod-*.dump.age' -printf '%T@ %p\n' 2>/dev/null | sort -nr | head -1 | cut -d' ' -f2-)"
fi
if [[ -n "$newest" && -f "$newest" ]]; then
    mtime="$(stat -c '%Y' "$newest")"
    age_h=$(( ( $(date +%s) - mtime ) / 3600 ))
    if (( age_h <= MAX_AGE_HOURS )); then
        check "backup_fresh" "true" "age_h=${age_h}"
    else
        check "backup_fresh" "false" "age_h=${age_h} max=${MAX_AGE_HOURS}"
    fi
else
    check "backup_fresh" "false" "no existe backup cifrado"
fi

# 2. Integridad: hash cifrado del manifiesto contra archivo actual.
if [[ -n "$newest" && -f "${newest}.manifest" ]]; then
    expected="$(sed -n 's/^encrypted_sha256=//p' "${newest}.manifest" | head -1)"
    actual="$(sha256sum "$newest" | awk '{print $1}')"
    if [[ -n "$expected" && "$expected" == "$actual" ]]; then
        check "manifest_integrity" "true" "sha256=${actual}"
    else
        check "manifest_integrity" "false" "hash no coincide"
    fi
else
    check "manifest_integrity" "false" "falta manifiesto"
fi

# 3. Ausencia de plaintext persistente en el directorio de backups.
plain_count="$(find "$BACKUP_DIR" -maxdepth 1 -type f \( -name '*.dump' -o -name '*.partial*' -o -name '*.sql' \) 2>/dev/null | wc -l | tr -d ' ')"
if [[ "$plain_count" == "0" ]]; then
    check "no_plaintext" "true" ""
else
    check "no_plaintext" "false" "archivos_plaintext=${plain_count}"
fi

# 4. Espacio libre.
available_mb="$(df -Pm "$BACKUP_DIR" 2>/dev/null | awk 'NR==2 {print $4}')"
if [[ -n "$available_mb" && "$available_mb" -ge "$MIN_FREE_MB" ]]; then
    check "disk_free" "true" "available_mb=${available_mb}"
else
    check "disk_free" "false" "available_mb=${available_mb:-0}"
fi

# 5. Subida remota verificable si el destino está configurado.
if [[ -n "$EXTERNAL_REMOTE" && -n "$newest" ]]; then
    if command -v rclone >/dev/null 2>&1; then
        name="$(basename "$newest")"
        expected="$(sed -n 's/^encrypted_sha256=//p' "${newest}.manifest" | head -1)"
        if remote_sha="$(rclone cat "${EXTERNAL_REMOTE}/${name}" 2>/dev/null | sha256sum | awk '{print $1}')" && [[ "$remote_sha" == "$expected" ]]; then
            check "remote_upload" "true" "sha256=${remote_sha}"
        else
            check "remote_upload" "false" "descarga remota/hash falló"
        fi
        if rclone lsf "${EXTERNAL_REMOTE}/${name}.manifest" >/dev/null 2>&1; then
            check "remote_manifest" "true" ""
        else
            check "remote_manifest" "false" ""
        fi
    else
        check "remote_upload" "false" "rclone no instalado"
    fi
fi

# 6. Última prueba de restauración documentada (operador, fuera del servidor).
if [[ -f "$RESTORE_MARKER" ]]; then
    rmtime="$(stat -c '%Y' "$RESTORE_MARKER")"
    age_days=$(( ( $(date +%s) - rmtime ) / 86400 ))
    if (( age_days <= RESTORE_MAX_AGE_DAYS )); then
        check "restore_drill" "true" "age_days=${age_days}"
    else
        check "restore_drill" "false" "age_days=${age_days} max=${RESTORE_MAX_AGE_DAYS}"
    fi
else
    check "restore_drill" "false" "sin marcador de restauración verificada"
fi

overall="true"
if (( ${#failures[@]} > 0 )); then overall="false"; fi
write_status "$overall"

if [[ "$overall" == "true" ]]; then
    printf 'HEALTH_OK\n'
else
    printf 'HEALTH_FAIL %s\n' "${failures[*]}" >&2
fi

# Opcional: dead-man externo sin costo si el propietario configura una URL.
if [[ -n "$HEALTHCHECK_URL" ]]; then
    if [[ "$overall" == "true" ]]; then
        if [[ -r "$HEALTHCHECK_TOKEN_FILE" ]]; then
            token="$(tr -d '\r\n' < "$HEALTHCHECK_TOKEN_FILE")"
            curl -fsS -m 10 -H "Authorization: Bearer ${token}" "$HEALTHCHECK_URL" >/dev/null || true
        else
            curl -fsS -m 10 "$HEALTHCHECK_URL" >/dev/null || true
        fi
    else
        if [[ -r "$HEALTHCHECK_TOKEN_FILE" ]]; then
            token="$(tr -d '\r\n' < "$HEALTHCHECK_TOKEN_FILE")"
            curl -fsS -m 10 -H "Authorization: Bearer ${token}" "${HEALTHCHECK_URL}/fail" >/dev/null || true
        else
            curl -fsS -m 10 "${HEALTHCHECK_URL}/fail" >/dev/null || true
        fi
    fi
fi

[[ "$overall" == "true" ]]
