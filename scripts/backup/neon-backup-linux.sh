#!/usr/bin/env bash
# Backup cifrado diario de Neon para host Linux (Droplet).
# - Ejecuta pg_dump 18 nativo y transmite el stream a age por FIFO.
# - Nunca escribe plaintext persistente ni pasa credenciales por argumentos.
# - Usa PGPASSFILE (0600) y exige TLS en la conexión a Neon.
# - Verifica la subida al destino externo cuando EXTERNAL_REMOTE está definido.
# - No aplica retención destructiva salvo RETENTION_DAYS>0 y RETENTION_APPLY=1.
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
LOG_FILE="${LOG_FILE:-/var/log/nonify-backup/backup.log}"
LOCK_FILE="${LOCK_FILE:-${BACKUP_DIR}/.backup.lock}"
PG_DUMP_BIN="${PG_DUMP_BIN:-/usr/lib/postgresql/18/bin/pg_dump}"
AGE_BIN="${AGE_BIN:-age}"
AGE_RECIPIENT="${AGE_RECIPIENT:-}"
DATABASE_DIRECT_URL="${DATABASE_DIRECT_URL:-}"
PGPASSFILE="${PGPASSFILE:-/etc/nonify-backup/pgpass}"
EXTERNAL_REMOTE="${EXTERNAL_REMOTE:-}"
REQUIRE_UPLOAD="${REQUIRE_UPLOAD:-1}"
MAX_AGE_WARNING_HOURS="${MAX_AGE_WARNING_HOURS:-36}"
RETENTION_DAYS="${RETENTION_DAYS:-0}"
RETENTION_APPLY="${RETENTION_APPLY:-0}"
MIN_FREE_MB="${MIN_FREE_MB:-512}"

mkdir -p "$BACKUP_DIR" "$(dirname "$LOG_FILE")"
chmod 700 "$BACKUP_DIR"
chmod 750 "$(dirname "$LOG_FILE")" 2>/dev/null || true

log() {
    printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*" | tee -a "$LOG_FILE" >&2
}

fail() {
    log "FAIL $*"
    exit 1
}

need() {
    command -v "$1" >/dev/null 2>&1 || fail "preflight: falta $1"
}

# Exclusión mutua: si otra ejecución está en curso se registra y sale sin duplicar.
exec 9>"$LOCK_FILE"
if ! flock -n 9; then
    log "SKIP otra ejecución en curso"
    exit 0
fi

trap 'rc=$?; if (( rc != 0 )); then log "FAIL rc=$rc linea=$LINENO"; fi' ERR
trap 'log "INTERRUPTED signal=TERM"; exit 143' TERM
trap 'log "INTERRUPTED signal=INT"; exit 130' INT
trap 'rm -rf "${TMP_DIR:-}"' EXIT

log "START pid=$$ host=$(hostname)"

need flock
need sha256sum
need "$AGE_BIN"
need "$PG_DUMP_BIN"
need mktemp
[[ "$AGE_RECIPIENT" == age1* ]] || fail "AGE_RECIPIENT inválido o ausente"
[[ -n "$DATABASE_DIRECT_URL" ]] || fail "DATABASE_DIRECT_URL ausente"
[[ "$DATABASE_DIRECT_URL" == postgres://* || "$DATABASE_DIRECT_URL" == postgresql://* ]] || fail "DATABASE_DIRECT_URL debe ser URL PostgreSQL"
[[ "$DATABASE_DIRECT_URL" != *-pooler* ]] || fail "DATABASE_DIRECT_URL debe ser conexión directa sin -pooler"
# Evita credenciales en la URL/argumentos: la contraseña vive solo en PGPASSFILE.
if [[ "$DATABASE_DIRECT_URL" =~ ^postgres(ql)?://[^/:]+:[^@]+@ ]]; then
    fail "la URL no debe incluir contraseña; use PGPASSFILE 0600"
fi
if [[ "$DATABASE_DIRECT_URL" == *sslmode=disable* ]]; then
    [[ "${ALLOW_INSECURE_TLS_FOR_TEST:-0}" == "1" ]] || fail "sslmode=disable prohibido en operación; use verify-full o require"
elif [[ "$DATABASE_DIRECT_URL" != *sslmode=require* && "$DATABASE_DIRECT_URL" != *sslmode=verify-full* && "$DATABASE_DIRECT_URL" != *sslmode=verify-ca* ]]; then
    # Agregamos sslmode=require si no viene explícito; Neon exige TLS.
    if [[ "$DATABASE_DIRECT_URL" == *\?* ]]; then
        DATABASE_DIRECT_URL="${DATABASE_DIRECT_URL}&sslmode=require"
    else
        DATABASE_DIRECT_URL="${DATABASE_DIRECT_URL}?sslmode=require"
    fi
fi
export PGPASSFILE
if [[ ! -s "$PGPASSFILE" ]]; then fail "PGPASSFILE ausente o vacío"; fi
if [[ "$(stat -c '%a' "$PGPASSFILE")" != "600" && "$(stat -c '%a' "$PGPASSFILE")" != "400" ]]; then
    fail "PGPASSFILE debe tener permisos 600 o 400"
fi

available_mb=$(df -Pm "$BACKUP_DIR" | awk 'NR==2 {print $4}')
if [[ -z "$available_mb" || "$available_mb" -lt "$MIN_FREE_MB" ]]; then
    fail "espacio libre insuficiente en $BACKUP_DIR (${available_mb:-?} MB < ${MIN_FREE_MB} MB)"
fi

if command -v "$PG_DUMP_BIN" >/dev/null 2>&1; then
    pg_version="$("$PG_DUMP_BIN" --version | awk '{print $3}')"
    case "$pg_version" in
        18.*) ;;
        *) fail "se requiere pg_dump 18, encontrado $pg_version" ;;
    esac
fi

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
NAME="nonify-prod-${STAMP}.dump.age"
MANIFEST_NAME="${NAME}.manifest"
ARCHIVE="${BACKUP_DIR}/${NAME}"
MANIFEST="${BACKUP_DIR}/${MANIFEST_NAME}"
PARTIAL="${ARCHIVE}.partial.$$"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/nonify-backup.XXXXXX")"
FIFO="${TMP_DIR}/plaintext.fifo"
PLAIN_SHA_FILE="${TMP_DIR}/plaintext.sha"
mkfifo "$FIFO"

cleanup_partial() {
    rm -f "$PARTIAL" 2>/dev/null || true
}
trap 'cleanup_partial; rm -rf "${TMP_DIR:-}"' EXIT
trap 'cleanup_partial; log "INTERRUPTED signal=TERM"; exit 143' TERM
trap 'cleanup_partial; log "INTERRUPTED signal=INT"; exit 130' INT

attempt=0
max_attempts="${MAX_ATTEMPTS:-3}"
created=0
while (( attempt < max_attempts )); do
    attempt=$((attempt + 1))
    rm -f "$PARTIAL" "$PLAIN_SHA_FILE" "$FIFO"
    mkfifo "$FIFO"
    "$AGE_BIN" --recipient "$AGE_RECIPIENT" --output "$PARTIAL" < "$FIFO" &
    age_pid=$!
    set +e
    "$PG_DUMP_BIN" --format=custom --no-owner --no-privileges --dbname="$DATABASE_DIRECT_URL" \
        | tee "$FIFO" | sha256sum | awk '{print $1}' > "$PLAIN_SHA_FILE"
    pipe_status=("${PIPESTATUS[@]}")
    wait "$age_pid"
    age_status=$?
    set -e
    if [[ "${pipe_status[0]}" == "0" && "$age_status" == "0" && -s "$PARTIAL" && -s "$PLAIN_SHA_FILE" ]]; then
        created=1
        break
    fi
    log "RETRY attempt=${attempt} pg_dump_rc=${pipe_status[0]:-?} age_rc=${age_status}"
    rm -f "$PARTIAL"
    sleep $(( attempt * 5 ))
done
(( created == 1 )) || fail "pg_dump/age falló tras ${max_attempts} intentos"

mv -f "$PARTIAL" "$ARCHIVE"
chmod 600 "$ARCHIVE"
PLAIN_SHA="$(tr -d ' \n' < "$PLAIN_SHA_FILE")"
ENC_SHA="$(sha256sum "$ARCHIVE" | awk '{print $1}')"
{
    printf 'created_at=%s\n' "$STAMP"
    printf 'source=neon-direct\n'
    printf 'plaintext_sha256=%s\n' "$PLAIN_SHA"
    printf 'encrypted_sha256=%s\n' "$ENC_SHA"
    printf 'recipient=%s\n' "$AGE_RECIPIENT"
    printf 'pg_dump_version=%s\n' "$("$PG_DUMP_BIN" --version | awk '{print $3}')"
    printf 'cipher=age-x25519\n'
} > "$MANIFEST"
chmod 600 "$MANIFEST"

if [[ -n "$EXTERNAL_REMOTE" ]]; then
    need rclone
    log "UPLOAD_START remote=${EXTERNAL_REMOTE}"
    upload_ok=0
    for upload_try in 1 2 3; do
        if rclone copyto "$ARCHIVE" "${EXTERNAL_REMOTE}/${NAME}" --s3-no-check-bucket >/dev/null 2>&1 \
            && rclone copyto "$MANIFEST" "${EXTERNAL_REMOTE}/${MANIFEST_NAME}" >/dev/null 2>&1; then
            remote_sha="$(rclone cat "${EXTERNAL_REMOTE}/${NAME}" 2>/dev/null | sha256sum | awk '{print $1}')"
            if [[ "$remote_sha" == "$ENC_SHA" ]]; then
                upload_ok=1
                break
            fi
        fi
        log "UPLOAD_RETRY attempt=${upload_try}"
        sleep $(( upload_try * 5 ))
    done
    if (( upload_ok != 1 )); then
        fail "verificación de subida falló para ${EXTERNAL_REMOTE}"
    fi
    log "UPLOAD_OK remote=${EXTERNAL_REMOTE}/${NAME} sha256=${ENC_SHA}"
elif [[ "$REQUIRE_UPLOAD" == "1" ]]; then
    fail "EXTERNAL_REMOTE no configurado y REQUIRE_UPLOAD=1"
else
    log "UPLOAD_SKIPPED REQUIRE_UPLOAD=0"
fi

# Retención no destructiva por defecto; los candidatos solo se listan.
if [[ "$RETENTION_DAYS" =~ ^[0-9]+$ ]] && (( RETENTION_DAYS > 0 )); then
    mapfile -t candidates < <(find "$BACKUP_DIR" -maxdepth 1 -type f -name 'nonify-prod-*.dump.age' -mtime "+${RETENTION_DAYS}" | sort)
    if (( ${#candidates[@]} > 0 )); then
        if [[ "$RETENTION_APPLY" == "1" ]]; then
            fail "retención destructiva bloqueada: requiere aprobación D-11 y procedimiento explícito"
        fi
        log "RETENTION_CANDIDATES count=${#candidates[@]} (no se elimina nada)"
    fi
fi

# Aviso de antigüedad; no es el monitoreo independiente.
newest_epoch=$(find "$BACKUP_DIR" -maxdepth 1 -type f -name 'nonify-prod-*.dump.age' -printf '%T@\n' | sort -nr | head -1 | cut -d. -f1)
now_epoch=$(date +%s)
if [[ -n "$newest_epoch" ]]; then
    age_h=$(( (now_epoch - newest_epoch) / 3600 ))
    if (( age_h > MAX_AGE_WARNING_HOURS )); then
        log "WARN backup_antiguo_horas=${age_h}"
    fi
fi

log "OK archivo=${ARCHIVE} encrypted_sha256=${ENC_SHA} plaintext_sha256=${PLAIN_SHA}"
printf 'BACKUP_OK=%s\n' "$ARCHIVE"
