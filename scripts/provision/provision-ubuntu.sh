#!/bin/sh
# Provisionamiento idempotente de un Droplet Ubuntu 24.04 para Nonify.
#
# Uso (como root, en un Droplet NUEVO):
#   NONIFY_OPERATOR_SSH_IP=<ip> sh scripts/provision/provision-ubuntu.sh
#
# Variables (sin valores secretos por defecto):
#   NONIFY_OPERATOR_SSH_IP     IP pública autorizada para SSH (obligatoria)
#   NONIFY_WG_SUBNET          Subred WireGuard (default 10.8.0.0/24)
#   NONIFY_WG_OPERATOR_PUBKEY Clave pública WireGuard del operador (opcional)
#   NONIFY_ADMIN_USER         Usuario administrativo (default nonify)
#   NONIFY_SWAP_SIZE_MB       Swap en MiB (default 2048)
#   NONIFY_TIMEZONE           Zona horaria (default America/Asuncion)
#   NONIFY_TAILSCALE_HOSTNAME Hostname en el tailnet (default hostname corto)
#   NONIFY_TAILSCALE_AUTHKEY_FILE  Archivo privado con una auth key de corta
#                             duración; nunca se versiona ni se imprime
#
# No incluye claves privadas, tokens ni secretos. La configuración privada del
# operador se transfiere aparte.
set -eu

[ "$(id -u)" -eq 0 ] || { echo 'Ejecutar como root.' >&2; exit 1; }
: "${NONIFY_OPERATOR_SSH_IP:?definí NONIFY_OPERATOR_SSH_IP}"
WG_SUBNET=${NONIFY_WG_SUBNET:-10.8.0.0/24}
WG_OPERATOR_PUBKEY=${NONIFY_WG_OPERATOR_PUBKEY:-}
ADMIN_USER=${NONIFY_ADMIN_USER:-nonify}
SWAP_MB=${NONIFY_SWAP_SIZE_MB:-2048}
TZ_NAME=${NONIFY_TIMEZONE:-America/Asuncion}
TS_HOSTNAME=${NONIFY_TAILSCALE_HOSTNAME:-$(hostname -s)}
TS_AUTHKEY_FILE=${NONIFY_TAILSCALE_AUTHKEY_FILE:-}

export DEBIAN_FRONTEND=noninteractive
export NEEDRESTART_MODE=a

apt-get update -qq
apt-get -y -qq upgrade
apt-get install -y -qq ca-certificates curl gnupg git ufw fail2ban wireguard-tools \
    chrony unattended-upgrades jq rsync

timedatectl set-timezone "$TZ_NAME"

# Swap
if ! swapon --show | grep -q /swapfile; then
    if [ ! -f /swapfile ]; then
        fallocate -l "${SWAP_MB}M" /swapfile || dd if=/dev/zero of=/swapfile bs=1M count="$SWAP_MB"
        chmod 600 /swapfile
        mkswap /swapfile >/dev/null
    fi
    swapon /swapfile
    grep -q '^/swapfile' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi
sysctl -w vm.swappiness=10 >/dev/null
grep -q '^vm.swappiness' /etc/sysctl.conf || echo 'vm.swappiness=10' >> /etc/sysctl.conf

# Docker (repositorio oficial)
if ! command -v docker >/dev/null 2>&1; then
    install -m 0755 -d /etc/apt/keyrings
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
    chmod a+r /etc/apt/keyrings/docker.asc
    echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
        > /etc/apt/sources.list.d/docker.list
    apt-get update -qq
    apt-get install -y -qq docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
fi
systemctl enable --now docker

# Rotación de logs Docker
cat > /etc/docker/daemon.json <<'EOF'
{
  "log-driver": "json-file",
  "log-opts": { "max-size": "10m", "max-file": "3" }
}
EOF
systemctl restart docker

systemctl enable --now chrony

# Usuario administrativo
if ! id "$ADMIN_USER" >/dev/null 2>&1; then
    useradd -m -s /bin/bash "$ADMIN_USER"
fi
usermod -aG sudo "$ADMIN_USER"
install -d -m 700 -o "$ADMIN_USER" -g "$ADMIN_USER" "/home/$ADMIN_USER/.ssh"
if [ -f /root/.ssh/authorized_keys ]; then
    cp /root/.ssh/authorized_keys "/home/$ADMIN_USER/.ssh/authorized_keys"
    chown "$ADMIN_USER:$ADMIN_USER" "/home/$ADMIN_USER/.ssh/authorized_keys"
    chmod 600 "/home/$ADMIN_USER/.ssh/authorized_keys"
fi

# SSH
cat > /etc/ssh/sshd_config.d/99-nonify.conf <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
PermitRootLogin prohibit-password
X11Forwarding no
MaxAuthTries 4
ClientAliveInterval 300
ClientAliveCountMax 2
EOF
sshd -t
systemctl reload ssh

# UFW
ufw default deny incoming >/dev/null
ufw default allow outgoing >/dev/null
ufw allow from "$NONIFY_OPERATOR_SSH_IP" to any port 22 proto tcp >/dev/null
ufw allow from "$WG_SUBNET" to any port 22 proto tcp >/dev/null
# SSH administrativo por Tailscale (se mantiene la regla pública restringida
# durante la migración y se retira solo tras validar Tailscale).
ufw allow in on tailscale0 to any port 22 proto tcp >/dev/null
ufw allow 80/tcp >/dev/null
ufw allow 443/tcp >/dev/null
ufw allow 51820/udp >/dev/null
ufw --force enable >/dev/null
systemctl enable --now fail2ban

# WireGuard
umask 077
mkdir -p /etc/wireguard
if [ ! -f /etc/wireguard/wg0.key ]; then
    wg genkey > /etc/wireguard/wg0.key
fi
chmod 600 /etc/wireguard/wg0.key
wg pubkey < /etc/wireguard/wg0.key > /etc/wireguard/wg0.pub
WG_SERVER_IP=$(printf '%s' "$WG_SUBNET" | cut -d/ -f1 | awk -F. '{print $1"."$2"."$3".1"}')
{
    echo '[Interface]'
    echo "Address = ${WG_SERVER_IP}/24"
    echo 'ListenPort = 51820'
    echo "PrivateKey = $(cat /etc/wireguard/wg0.key)"
    echo 'SaveConfig = false'
    if [ -n "$WG_OPERATOR_PUBKEY" ]; then
        echo
        echo '[Peer]'
        echo "PublicKey = ${WG_OPERATOR_PUBKEY}"
        echo "AllowedIPs = ${WG_SUBNET%/*}.2/32"
    fi
} > /etc/wireguard/wg0.conf
chmod 600 /etc/wireguard/wg0.conf
systemctl enable --now wg-quick@wg0

# Tailscale (VPN administrativa)
if ! command -v tailscale >/dev/null 2>&1; then
    curl -fsSL https://pkgs.tailscale.com/stable/ubuntu/noble.noarmor.gpg \
        | tee /usr/share/keyrings/tailscale-archive-keyring.gpg >/dev/null
    curl -fsSL https://pkgs.tailscale.com/stable/ubuntu/noble.tailscale-keyring.list \
        | tee /etc/apt/sources.list.d/tailscale.list >/dev/null
    apt-get update -qq
    apt-get install -y -qq tailscale
fi
systemctl enable --now tailscaled
if [ -n "$TS_AUTHKEY_FILE" ]; then
    [ -f "$TS_AUTHKEY_FILE" ] || { echo 'No existe NONIFY_TAILSCALE_AUTHKEY_FILE.' >&2; exit 66; }
    # file: evita exponer la clave en argv o logs.
    tailscale up --hostname "$TS_HOSTNAME" --auth-key="file:${TS_AUTHKEY_FILE}"
else
    echo "Tailscale instalado. Autenticá con: tailscale up --hostname ${TS_HOSTNAME}"
fi

systemctl enable unattended-upgrades
dpkg-reconfigure -f noninteractive unattended-upgrades || true

echo "PROVISION_OK"
echo "WG_SERVER_PUBLIC_KEY=$(cat /etc/wireguard/wg0.pub)"
echo "WG_SERVER_ADDRESS=${WG_SERVER_IP}"
