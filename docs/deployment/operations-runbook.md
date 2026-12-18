# Runbook operativo — Nonify

Consolida el estado real posterior al cierre de infraestructura. Sin secretos:
los valores privados viven solo en el equipo del operador (`600`).

## Acceso administrativo

| Vía | Alias | Uso |
|---|---|---|
| Tailscale + OpenSSH | `nonify-prod` | Vía principal (`nonify-01.tail7cd9e1.ts.net`) |
| SSH público restringido | `nonify-prod-recovery` | Recuperación (solo IP del operador) |
| WireGuard manual | `nonify-prod-vpn` | Contingencia histórica, desactivada |

- Usuario `nonify` con sudo; root solo con clave para recuperación.
- `PasswordAuthentication no`, `StrictHostKeyChecking` activo.
- Host key verificada por doble vía (pública y Tailscale coinciden).

## Tailscale

- Tailnet: `tail7cd9e1.ts.net`. Servidor `nonify-01` (`100.85.243.71`),
  operador WSL `nonify-operator` (`100.119.130.1`).
- Política lista para aplicar: `docs/deployment/tailscale-policy.hujson`
  (solo el operador autorizado por TCP 22 hacia `tag:nonify-prod`).
- Licenciamiento: el plan Personal es para uso no comercial según la FAQ
  oficial; el uso comercial corresponde a Standard (USD 8/usuario/mes).
  Ver el Infrastructure Closure Report para la consulta preparada a soporte.
- Si Tailscale no es elegible: reactivar WireGuard manual
  (`wg-quick up wg-operator-1` en el operador y `wg-quick@wg0` en el servidor)
  y reabrir UDP 51820 en firewall de DigitalOcean y UFW.

## GHCR y despliegue por digest

```sh
# En el VPS, desde /opt/nonify (tag desplegado)
export NONIFY_COMPOSE_ENV=/opt/nonify/compose.env
export NONIFY_COMPOSE_PROJECT=nonify
export NONIFY_MIGRATION_ENV_FILE=/opt/nonify/.env.migration
sh docker/scripts/deploy-production.sh manifiesto.env --backup /ruta/backup.dump
```

- El manifiesto fija `ghcr.io/dployar/clubmas@sha256:<digest>` (nunca `latest`).
- El script valida imagen, migra con conexión directa, recrea servicios,
  fuerza la recreación de Nginx, valida con `nginx -t`, recarga, sondea el
  upstream y usa `/up` como única compuerta. Ver
  `docs/deployment/nginx-upstream-reliability.md`.
- Rollback: el script restaura `compose.env.previous`, levanta la versión
  previa y recarga Nginx. El esquema de base de datos no se revierte solo.

## Backups

- Script: `scripts/backup/neon-backup.sh` (dump custom + `age` + SHA-256).
- Tarea diaria en Windows (Programador de tareas) invocando WSL; se ejecuta
  al volver a estar disponible si fue omitida. Ver `scripts/backup/README.md`.
- Verificar frescura: si el `.dump.age` más reciente supera 48 h, hay un
  problema (Windows apagado o tarea fallida). La tarea escribe
  `BACKUP_STALE.txt` en el directorio de backups.
- Restauración aislada periódica con `docker/scripts/postgres.sh restore`
  sobre una base `restore_*` en PostgreSQL 18 desechable.
- La clave `age` debe tener copia independiente protegida; sin ella los
  backups son irrecuperables.

## Renovación de certificados

- Borde (Cloudflare): automático (Let's Encrypt, `*.nonify.app`).
- Origen: Cloudflare Origin CA ECC, clave generada en el servidor
  (`/etc/nginx/tls/`). Renovar antes del vencimiento (2029-12-17) emitiendo un
  nuevo certificado con un CSR nuevo y reemplazando
  `cloudflare-fullchain.pem` + `cloudflare-privkey.pem` (600), luego
  `nginx -t && nginx -s reload`.

## Incidentes

1. Confirmar vía Tailscale (`ssh nonify-prod`); si falla, recuperación pública
   restringida; si falla, consola del Droplet.
2. Revisar `docker ps`, logs de app/worker/scheduler/nginx y `/up`.
3. Sospecha de upstream stale tras recreación: `nginx -s reload`.
4. Falla de despliegue: el script ya revirtió; verificar `compose.env.previous`.
5. Pérdida de datos: restaurar el último backup verificado en `restore_*`,
   conciliar escrituras posteriores y recién entonces cambiar producción,
   con autorización específica.

## Costos recurrentes

| Servicio | Costo |
|---|---|
| DigitalOcean (1 Droplet) | USD 6/mes |
| Neon / Cloudflare / Cloudinary / Resend / Turnstile / GitHub | USD 0 (planes gratuitos) |
| Tailscale | USD 0 (Personal, sujeto a confirmación comercial) |

## Dependencias externas

DigitalOcean (cómputo/firewall), Neon (PostgreSQL 18), Cloudflare (DNS/TLS/WAF,
Turnstile), Cloudinary (imágenes), Resend (correo), GitHub/GHCR (código e
imágenes), Tailscale (acceso administrativo).
