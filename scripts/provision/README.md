# Provisionamiento reproducible de Nonify

Este directorio contiene lo necesario para reconstruir el servidor de Nonify en
DigitalOcean sin depender de configuración manual no documentada.

## Separación público / privado

- **Público (este repositorio):** script idempotente, nombres de variables,
  documentación y valores por defecto no sensibles.
- **Privado (operador):** claves SSH y WireGuard, IP autorizada del operador,
  `.env.prod`, `.env.migration`, `compose.env`, certificados y tokens. Nunca se
  versionan.

## Requisitos del operador

- WSL Ubuntu-24.04 o equivalente, con `ssh` y una clave autorizada.
- Droplet Ubuntu 24.04 de 1 vCPU / 1 GiB / 25 GiB en `nyc1`.
- Acceso a DigitalOcean, Cloudflare y Neon mediante MCP o CLI.
- Una IP de operador autorizada para SSH (variable `NONIFY_OPERATOR_SSH_IP`).

## Reconstrucción paso a paso

1. **Droplet** (DigitalOcean MCP): crear `nonify-01`, `nyc1`, `s-1vcpu-1gb`,
   `ubuntu-24-04-x64`, VPC existente, clave `nonify-ops`, sin backups pagos.
2. **Firewall** (DigitalOcean MCP): asociar el firewall existente; permitir
   22 solo desde la IP del operador y la subred WireGuard, 80/443 y 51820/udp.
3. **Provisionamiento:** copiar este directorio al servidor y ejecutar como
   root:

   ```sh
   NONIFY_OPERATOR_SSH_IP=<ip-operador> \
   NONIFY_WG_OPERATOR_PUBKEY=<clave-publica-wg-del-operador> \
   sh scripts/provision/provision-ubuntu.sh
   ```

4. **WireGuard del operador:** actualizar `Endpoint` a la nueva IP pública y
   `PublicKey` a la clave pública del servidor que imprime el script. Levantar
   el túnel local y verificar handshake y `ssh` a la IP privada.
5. **Secretos:** transferir `.env.prod` y `.env.migration` con `scp`, permisos
   `600`, propietario `root`. Crear `compose.env` con los hosts, rutas TLS y la
   referencia de imagen.
6. **TLS de origen:** generar clave y CSR en el servidor, emitir el certificado
   con Cloudflare Origin CA y instalar `cloudflare-fullchain.pem` /
   `cloudflare-privkey.pem` (600).
7. **Real IP de Cloudflare:** generar `/etc/nginx/real-ip.conf` desde
   `https://www.cloudflare.com/ips-v4` y `ips-v6`.
8. **Aplicación:** clonar el tag aprobado, cargar o descargar la imagen,
   `docker compose --env-file compose.env -f compose.production.yml up -d --wait`.
9. **DNS** (Cloudflare MCP): apuntar los A de apex y `app` a la nueva IP,
   conservando proxy, MX, SPF, DKIM y DMARC.
10. **Validación:** `/up`, login, worker, scheduler, HTTPS, reinicio del
    Droplet y reconexión SSH/WireGuard.

## Tailscale como VPN administrativa

El plan **Personal** de Tailscale es gratuito (hasta 6 usuarios, dispositivos
ilimitados, 50 recursos etiquetados, MagicDNS, ACL y SSH básico). El plan
**Standard** cuesta USD 8 por usuario/mes. La cuenta debe crearse una sola vez y
usarse para fines legítimos según sus términos; no se usa un plan personal para
fines comerciales si sus condiciones no lo permiten.

### Registro seguro

```sh
# En el servidor, con una auth key de corta duración en un archivo privado (600):
tailscale up --hostname nonify-01 --auth-key="file:/ruta/privada/authkey"

# Sin auth key (requiere autenticación interactiva):
tailscale up --hostname nonify-01
```

La auth key se genera en la consola de Tailscale, con expiración corta, uso
único y etiquetas limitadas. **Nunca** se versiona, imprime ni incluye en
cloud-init. El script acepta `NONIFY_TAILSCALE_AUTHKEY_FILE` y la pasa como
`file:` para no exponerla en `argv`.

No se habilitan Funnel, Serve, exit node, subnet routing ni Tailscale SSH;
OpenSSH sobre `tailscale0` es suficiente.

### Política de acceso (ejemplo, se aplica en la consola)

```
tagOwners:
  tag:nonify-prod: [group:operators]

grants:
  - src: [group:operators]
    dst: [tag:nonify-prod]
    ip: [tcp:22]

tests: []
```

Reemplaza la política `allow-all` por defecto. No se exponen PostgreSQL, Docker
API, puertos internos, worker ni scheduler. Cada operador usa identidad
individual y MFA si el proveedor de identidad lo permite.

### Migración sin perder acceso

1. Mantener WireGuard y la regla SSH pública restringida.
2. Instalar Tailscale en servidor y operador.
3. Autenticar ambos dispositivos.
4. Aplicar la política restrictiva.
5. Verificar MagicDNS (`tailscale status`, `tailscale ip`, `tailscale ping`).
6. Verificar SSH por `tailscale0` en una segunda sesión independiente.
7. Verificar `sudo` y el funcionamiento de Nonify.
8. Desactivar WireGuard temporalmente y reconfirmar SSH.
9. Reiniciar el Droplet y verificar persistencia.
10. Retirar WireGuard y cerrar UDP 51820 solo después de la validación.

### Recuperación

Conservar copia protegida de `wg-operator-*.conf`, la clave SSH
`id_ed25519_nonify` y la regla SSH pública restringida a la IP autorizada hasta
completar la validación. Si Tailscale falla: reactivar WireGuard, restaurar la
regla anterior y volver a validar antes de retirar el mecanismo de recuperación.

## Idempotencia

El script verifica cada recurso antes de crearlo (paquetes, swap, usuario,
reglas UFW, configuración Docker/WireGuard) y puede ejecutarse de nuevo sin
reinstalar ni sobrescribir datos. No ejecutarlo sobre producción sin
autorización.
