#!/bin/sh
# Validacion posterior de la politica restrictiva de Tailscale.
#
# Uso (luego de aplicar docs/deployment/tailscale-policy.hujson):
#   sh scripts/ops/verify-tailscale-access.sh
#
# Esperado DESPUES de aplicar la politica:
#   - TCP 22 hacia nonify-01: PERMITIDO (OpenSSH con clave)
#   - TCP 443/5432/8000 hacia nonify-01 por Tailscale: DENEGADO
#   - Desde el servidor hacia el operador: DENEGADO
#
# Antes de aplicar la politica (allow-all) los chequeos de denegacion
# fallaran: eso confirma que la politica todavia no esta activa.
set -u

HOST=${1:-nonify-01.tail7cd9e1.ts.net}
IP=${2:-100.85.243.71}

probe() {
    port=$1
    if timeout 6 sh -c "exec 3<>/dev/tcp/$IP/$port" 2>/dev/null; then
        echo "ABIERT0 tcp/$port"
    else
        echo "CERRADO tcp/$port"
    fi
}

echo "== $HOST ($IP) =="
for port in 22 443 5432 8000; do probe "$port"; done

echo "== SSH (debe autenticar con la clave del operador) =="
timeout 15 ssh -o BatchMode=yes -o ConnectTimeout=10 -o IdentitiesOnly=yes \
    -o IdentityAgent=none -i "$HOME/.ssh/id_ed25519_nonify" "nonify@$IP" \
    'echo SSH_OK; id -un' 2>&1 | tail -2

echo "== MagicDNS =="
getent hosts "$HOST" || echo "MagicDNS: sin resolucion en este entorno"
