# Nonify Core · Informe de despliegue a producción

**Fecha del despliegue:** 2026-12-16 (America/Asuncion)
**Estado:** Nonify Core desplegado y accesible en `https://app.nonify.app`. Piloto comercial condicionado.

## Resumen

Se aprovisionó un único Droplet básico en DigitalOcean, se configuró el servidor con acceso SSH por clave, firewall en dos capas, WireGuard, Docker, PostgreSQL 16 persistente y se desplegó la imagen `nonify-core:v0.1.0-rc.1` del commit `ff85f4e` (tag `v0.1.0-rc.1`). El dominio `app.nonify.app` resuelve al Droplet con certificado Let's Encrypt válido y el health check responde 200. El 2026-12-16 el cutover migró producción a Neon PostgreSQL 18; las secciones históricas sobre PostgreSQL local describen el estado previo.

Quedan limitaciones que impiden incorporar clientes reales: no existe un destino externo duradero autorizado para los respaldos, falta confirmar los buzones de recepción y el túnel WireGuard del operador no pudo probarse desde el host de despliegue. El envío transaccional con Resend fue verificado el 2026-12-16.

## Región

| Campo | Valor |
|---|---|
| Región | `nyc1` (Nueva York) |
| Justificación | DigitalOcean no opera región en Sudamérica. Entre las regiones que ofrecen `s-1vcpu-1gb`, `nyc1` es la más razonable para conectividad desde Paraguay por latencia y cobertura de red. |
| Precio verificado del plan | USD 6,00/mes (0,00893 USD/hora), 1 vCPU, 1 GiB RAM, 25 GiB SSD, 1 TB transferencia |

## Recursos aprovisionados

| Recurso | Identificador |
|---|---|
| Proyecto DigitalOcean | No creado: el MCP conectado no expone herramientas de proyectos |
| Droplet `nonify-01` | ID `630656432` |
| IPv4 pública | `137.184.48.244` |
| IPv4 privada (VPC) | `10.20.0.2` |
| VPC `nonify-vpc` | `78275194-2557-4ec7-942e-f0c6405b0cee` · `10.20.0.0/20` |
| Firewall `nonify-firewall` | `f4be1a8b-c735-4b2e-a38f-884eff8bb3d9` |
| Clave SSH `nonify-ops` | ID `61644051` |
| Etiquetas | `nonify`, `production`, `dployar`, `mvp` |
| SO | Ubuntu 24.04.5 LTS, AMD64 |

El firewall del proveedor permite únicamente:

- TCP 22 desde `181.121.10.93/32` (IP administrativa) y, a nivel local, desde la VPN `10.8.0.0/24`.
- TCP 80 y 443 desde Internet.
- UDP 51820 (WireGuard) desde Internet.
- ICMP entrante.
- Salida TCP, UDP e ICMP sin restricción.

## Seguridad del servidor

- Acceso SSH solo por clave. `PermitRootLogin no`, `PasswordAuthentication no`, `MaxAuthTries 3`, usuario administrador no root `nonify` con sudo.
- UFW activo con política de entrada denegada. fail2ban activo (`sshd`, 3 intentos, 1 hora de bloqueo).
- Actualizaciones de seguridad automáticas (`unattended-upgrades`) y lista de cambios.
- 2 GiB de swap con `vm.swappiness=10`; journald limitado a 200 MB.
- Sincronización horaria por `systemd-timesyncd`; zona `America/Asuncion`.
- Docker publica 80/443 en Nginx. PostgreSQL, la app y los procesos internos no publican puertos. Verificado externamente: 5432 y 8000 cerrados.
- PostgreSQL con `shared_buffers=64MB` y `max_connections=30` (valores del Compose de producción); app con pool máximo de 5 conexiones y `GOMEMLIMIT`.

## Release e imagen

| Campo | Valor |
|---|---|
| Versión | `v0.1.0-rc.1` |
| Commit | `ff85f4e223092a5ce906d856775915f952976bf7` |
| Tag | `v0.1.0-rc.1`, local y remoto, resuelve al mismo commit |
| Rama | `main` sincronizada con `origin/main` |
| MCP Nonify | No integrado. `feat/nonify-mcp` preservado. T072 y SC-010 pendientes |

| Campo | Valor |
|---|---|
| Referencia de imagen | `nonify-core:v0.1.0-rc.1` |
| Image ID | `sha256:ef2206af96798ff3868b72c0164d7c0e705bf7162bb5fd80dd1c2b04d8deb3fd` |
| Tamaño | 20 158 463 bytes |
| Usuario | `65534:65534` |
| Arquitectura | `linux/amd64` |

Artefactos en `~/nonify-release/` con checksums:

```
29f33f8fbf2b00dea698a51446403d103ee2893a4bb2c96cedd20f16dd1e8472  v0.1.0-rc.1.image.tar.gz
e67ac27e7026984e76b88efb95bfec56eea21cd824bc04fb89652e9df3631711  v0.1.0-rc.1.deploy.tar.gz
e1afa6a3f0ca090ca12d2f24124510e7fcff7b84e2ce69fe8ce4077c79f004c3  v0.1.0-rc.1.image.txt
```

La imagen se construyó fuera del VPS y se transfirió por SSH (equivalente a WireGuard cuando el túnel no está disponible en el host de build).

## Dominios y TLS

| Nombre | Estado |
|---|---|
| `app.nonify.app` | Registro A `137.184.48.244` en Namecheap. Certificado válido. |
| `nonify.app` | Sin cambios: conserva los A existentes (`216.198.79.1`, `64.29.17.1`), MX, CNAME `send`/`rsend`, DMARC y DKIM. Devuelve 404 desde el origen actual. La redirección al app queda pendiente de decisión de negocio. |
| `app-staging.nonify.app` | No publicado. Staging no desplegado. |
| `mcp.nonify.app` | No publicado. MCP en NO-GO. |

- DNS gestionado en Namecheap al momento del despliegue inicial (estado previo a la zona pendiente de Cloudflare documentada en `cloudflare-configuration.md`, 2026-12-16).
- TLS: Let's Encrypt, `app.nonify.app`, emitido 2026-12-16, vence 2027-03-16. Renovación automática con hooks que detienen y reinician Nginx; `certbot renew --dry-run` exitoso.
- Nginx sirve HTTPS con redirección 308 desde HTTP y `ssl_reject_handshake` para nombres desconocidos.
- Estado inicial sin proxy/WAF de Cloudflare; la preparación de la zona pendiente, reglas y Full (strict) se documenta en `cloudflare-configuration.md`. Los rangos de Cloudflare están cargados en `real-ip.conf` para el día que se habilite.

## Correo transaccional

- Registros DNS existentes de Resend preservados (DKIM `resend._domainkey`, CNAME `send`, DMARC).
- `RESEND_API_KEY` en el `.env` disponible estaba vacía al momento del despliegue. **Actualización 2026-12-16:** la clave de producción actual funciona, el dominio `nonify.app` figura verificado en Resend y un correo de prueba a `delivered@resend.dev` fue entregado.
- Consecuencia: verificación de correo, recuperación de contraseña, invitaciones y notificaciones no pueden entregarse. El administrador de prueba se marcó verificado directamente en la base como intervención de prueba documentada.
- No se contrataron planes adicionales.

## VPN

- WireGuard activo (`wg-quick@wg0`, `10.8.0.1/24`, UDP 51820), peer `operador-1` (`10.8.0.2/32`), NAT hacia la VPC y UFW con reenvío permitido hacia `eth1`.
- Configuración del cliente en `~/.config/nonify/wg-operator-1.conf` (0600). La clave privada del cliente no se conserva en el servidor.
- No se pudo validar el túnel desde el host de despliegue porque no tiene cliente WireGuard instalado. El acceso SSH se mantuvo restringido a la IP administrativa, sin cerrarlo, hasta esa validación.

## PostgreSQL, backup y restauración

- PostgreSQL 16-alpine en Docker con volumen persistente `nonify-prod_pgdata`, sin puerto publicado, base `nonify`, usuario `nonify` exclusivo.
- 39 migraciones aplicadas; seeder `roles` ejecutado; sin seeders demo.
- Respaldo lógico `pg_dump` (formato custom) cifrado con `age`. Identidad de descifrado custodiada fuera del VPS (`~/.config/nonify/backup-age.key`); copia cifrada externa en `~/nonify-backups/`.
- Restauración verificada desde la copia externa en la base independiente `restore_acceptance`: `users=1`, `merchants=1`, `branches=1`, `migrations=39`, coincidente con producción.
- Limitación: no hay almacenamiento externo duradero (S3/Spaces) autorizado. La copia en la máquina del operador no cumple el requisito de recuperación ante desastre. Se mantiene bloqueada la incorporación de clientes reales hasta resolverlo.

## Consumo de recursos

| Métrica | Valor |
|---|---|
| RAM total / disponible | 961 MB / 452 MB |
| Swap | 2 GiB, 22 MB usados |
| Disco | 5,6 GB de 24 GB (24%) |
| CPU | 1 vCPU, load average 0,01 |
| Nginx | 4,18 MB / 48 MB |
| Scheduler | 6,66 MB / 140 MB |
| Worker | 7,09 MB / 140 MB |
| App | 6,72 MB / 180 MB |
| PostgreSQL | 16,75 MB / 270 MB |
| Eventos OOM | Ninguno |

## Comprobaciones ejecutadas

| Comprobación | Resultado |
|---|---|
| `https://app.nonify.app/up` | 200 |
| `https://app.nonify.app/` | 200 |
| `https://app.nonify.app/mcp` | 404 |
| Certificado TLS | Válido (`ssl_verify_result=0`) |
| Inicio de sesión del administrador | OK |
| Panel `/admin` | OK |
| Alta de comercio y sucursal ficticios | OK |
| Persistencia tras reinicio de contenedores | OK (comercio y sucursal conservados) |
| Health checks de app, Nginx y PostgreSQL | Sanos |
| PostgreSQL y puerto 8000 desde Internet | Cerrados/filtrados |
| Backup cifrado y restauración | OK |
| VPN desde el host de despliegue | No verificada (sin cliente WireGuard) |
| Canje de cupón y doble canje | No ejecutado en producción |
| Aislamiento entre organizaciones | No ejecutado en producción |

No se reportan como exitosas las comprobaciones no ejecutadas.

## Actualización

1. Construir la nueva imagen fuera del VPS y registrar versión, commit, ID y checksums.
2. Transferirla y cargarla; extraer la configuración de la versión en `/srv/nonify/releases/<versión>`.
3. Generar y verificar un respaldo cifrado externo.
4. `compose stop nginx app worker scheduler` manteniendo PostgreSQL.
5. `compose run --rm --no-deps app migrate --force` y `compose up -d --wait`.
6. Revisar `compose ps`, health checks y logs sin datos sensibles.

## Rollback

1. Volver al directorio de la versión anterior y ajustar `NONIFY_IMAGE` en `compose.env`.
2. `compose up -d --wait`.
3. Si el esquema es incompatible o hay corrupción, conservar la base actual y restaurar la última copia verificada en una base separada, conciliando escrituras antes de cambiar el destino.
4. No eliminar volúmenes ni bases.

## Costos

| Rubro | USD/mes |
|---|---:|
| Droplet `s-1vcpu-1gb` | 6,00 |
| VPC, firewall, IPv4 pública y 1 TB de transferencia | Incluido |
| WireGuard autogestionado | 0,00 |
| Backup del Droplet / snapshot | No contratado |
| Spaces / almacenamiento externo | No contratado |
| Cloudflare / Resend | No hay plan de pago contratado |
| **Total efectivo** | **6,00 más impuestos** |

## Incidencias y riesgos residuales

1. Sin clave válida de Resend: correo transaccional inoperativo.
2. Sin destino externo duradero para respaldos: recuperación ante pérdida total del VPS no garantizada.
3. VPN configurada pero no validada desde este host; SSH público sigue limitado a la IP administrativa.
4. DNS en Namecheap sin proxy/WAF de Cloudflare; no se aplicó Full (strict) ni reglas de borde.
5. Redirección de `nonify.app` al app pendiente; el apex sigue apuntando al origen anterior.
6. Staging no desplegado (`app-staging`).
7. Kernel actualizado pendiente de reinicio (corriendo 6.8.0-149, instalado 6.8.0-155).
8. Base `restore_acceptance` y datos ficticios de QA permanecen en el servidor para evidencias; deben depurarse antes de la apertura.
9. Sin alertas de disco/monitoreo externo; solo métricas manuales de Docker.

## Decisiones

- **Infraestructura operativa: GO.**
- **Nonify Core desplegado: GO.**
- **Piloto comercial: GO CONDICIONADO.** Requiere clave de Resend, destino externo de backups, validación de VPN y aprobaciones comerciales, legales y fiscales.
- **Lanzamiento público general: NO-GO.**
- **MCP público: NO-GO.**

---

## Actualización · candidato local v0.1.0-rc.2 (2026-12-16)

Esta actualización no modifica producción desplegada (`v0.1.0-rc.1`): documenta el candidato local preparado en el worktree `chore/v0.1.0-rc.2` y la configuración de infraestructura asociada. No se ejecutó cutover, migración de datos, despliegue, push de etiqueta ni borrado de bases o volúmenes.

### Automatización incorporada

- `.github/workflows/ci.yml`: conserva el CI moderno de `main` (PostgreSQL 18 descartable, `AVATARS_DRIVER=memory`, E2E Chromium + WebKit, seed demo, accesibilidad, artifacts, Security y Lighthouse) y suma Staticcheck, `bun run test:frontend`, validación de Compose, migraciones idempotentes y build Docker local sin publicación. Las acciones de terceros están fijadas a SHAs verificados.
- `.github/workflows/docker-release.yml`: publicación manual en GHCR mediante `workflow_dispatch` con confirmación explícita `confirm=PUBLISH` y validación de que la etiqueta semver (`version` o ref de tag) exista y apunte al commit seleccionado; el disparador automático por etiqueta de release queda deshabilitado hasta autorización expresa (`ghcr.io/dployar/clubmas`), `linux/amd64`, etiquetas de release + commit, digest inmutable, SBOM y provenance. Permisos: `contents: read` global y `packages: write` solo en el job de publicación.
- `.github/workflows/deploy-production.yml`: aprobación manual con `workflow_dispatch`, input obligatorio `authorized=APPROVED` y environment `production`; acepta versión o digest, valida coincidencia contra GHCR y emite `deployment-manifest.env`. No abre SSH ni corre en el VPS y no se ejecuta sin aprobación explícita.

### Neon PostgreSQL

- Proyecto `Nonify-Prod` (`silent-darkness-01943743`), región `aws-us-east-2`, PostgreSQL 18.7, rama `production` (`br-late-night-bdwgfzwt`), base `nonify_prod`.
- La base de producción se inicializó con las 39 migraciones, el seeder `roles` y el administrador inicial. No se migraron los datos ficticios de QA del PostgreSQL local.
- Rol de ejecución `nonify_app` con URL pooled; permisos por defecto configurados para tablas y secuencias futuras creadas por `neondb_owner`.
- Rol `neondb_owner` con URL directa (sin `-pooler`) reservado para migraciones y respaldos en un archivo de operador separado (`.env.migration`, modo `0600`, ignorado por Git). `.env.prod` (modo `0600`, ignorado por Git) contiene solo variables consumidas por la app y la URL pooled. `DATABASE_DIRECT_URL` es la variable canónica de la conexión directa; se admite el alias legado `NONIFY_DIRECT_DATABASE_URL`.
- TLS con `sslmode=require` y `channel_binding=require`.

### Compose y recuperación

- `compose.production.yml` sin servicio `postgres`, sin volumen `pgdata` y sin `NONIFY_DB_ENV_FILE`; app, worker y scheduler conectan a Neon con `DATABASE_URL`.
- `docker/scripts/postgres.sh` adaptado a conexión directa de Neon con cliente efímero `postgres:18-alpine`; backup con `DATABASE_DIRECT_URL` (acepta alias `NONIFY_DIRECT_DATABASE_URL`) y restauración de ensayo solo en base `restore_*` (por nombre de base o `NONIFY_RESTORE_DATABASE_URL`).
- Scripts operados por VPN en el VPS: `docker/scripts/deploy-production.sh` (config check, backup opcional, migraciones controladas, actualización y health checks con rollback automático de configuración) y `docker/scripts/rollback-production.sh`. Ninguno construye imágenes ni elimina volúmenes.
- Runbook actualizado en `docs/deployment/mvp-release-candidate.md`.

### Estado de producción y pendientes

- El cutover a Neon se ejecutó el 2026-12-16 con la imagen `nonify-core:v0.1.0-rc.1` (ver la sección de cutover más abajo). El PostgreSQL local quedó detenido, con su volumen y respaldos preservados.
- Siguen pendientes: destino externo duradero autorizado para backups cifrados, confirmación de los buzones `hola@` y `beneficios@`, validación del túnel WireGuard desde el equipo operador, redirección de `nonify.app`, staging y aprobaciones comerciales/legales/fiscales. Resend quedó verificado el 2026-12-16.
- MCP continúa en NO-GO (T072 y SC-010 pendientes).

---

## Cutover a Neon PostgreSQL 18 (2026-12-16)

**Estado:** ejecutado y verificado. **Imagen:** `nonify-core:v0.1.0-rc.1` (`sha256:ef2206af96798ff3868b72c0164d7c0e705bf7162bb5fd80dd1c2b04d8deb3fd`). **Destino:** Neon `Nonify-Prod` (`silent-darkness-01943743`), branch `production`, base `nonify_prod`, PostgreSQL 18.7.

### Datos e inventario

- Inventario local: 1 usuario, 1 comercio ficticio de QA, 1 sucursal, 3 audit logs, 96 sesiones, 0 organizaciones, 0 beneficios, 0 cupones, 0 canjes y 39 migraciones. Tamaño: 9639 kB.
- No se encontraron datos comerciales reales. Se autorizó inicializar Neon con migraciones, seeder `roles` y administrador inicial; no se copiaron los datos ficticios de QA.
- Respaldo definitivo del PostgreSQL local: cifrado con `age`, modo 600, restaurado y verificado.

### Configuración

- `.env.prod` (ignorado por Git, modo 600): solo variables de runtime con `DATABASE_URL` pooled, `DB_MAX_CONNECTIONS=5`, `APP_DEBUG=false`, `SESSION_SECURE_COOKIE=true`; la URL directa vive en `.env.migration` (modo 600), no en `.env.prod`.
- En el VPS: `app.env` usa la URL pooled; `migration.env` (modo 600) contiene `DATABASE_DIRECT_URL` directa para migraciones y respaldos; `compose.env` ya no define `NONIFY_DB_ENV_FILE`.
- Copias de rollback: `app.env.pre-neon` y `compose.env.pre-neon`.
- El runtime no recibe `DATABASE_DIRECT_URL`, `NONIFY_DIRECT_DATABASE_URL` ni `NONIFY_RESTORE_DATABASE_URL` (forzados vacíos en Compose).
- **Excepción documentada al Principio XII (PostgreSQL en red privada / backups):** producción usa PostgreSQL gestionado en Neon fuera del Droplet, con TLS (`sslmode=require`, `channel_binding=require`), autorizado para el cutover del 2026-12-16. La incorporación de clientes reales permanece bloqueada hasta contar con un respaldo externo cifrado duradero autorizado y una restauración verificada.

### Verificaciones

| Comprobación | Resultado |
|---|---|
| 39 migraciones en PG18.7 | PASS |
| Seeder `roles` (5 roles, 7 permisos, 13 relaciones) | PASS |
| Administrador inicial y correo verificado | PASS |
| Escritura por pooler PgBouncer | PASS |
| `nonify_app` sin `CREATE` de esquema, con DML y secuencias | PASS |
| Pruebas unitarias e integración sobre Neon | PASS |
| Pruebas feature (118) sobre PostgreSQL 18 local | PASS |
| Prueba de carga de canjes sobre PostgreSQL 18 local | PASS (1,16 s) |
| Restauración de respaldo local en PG18 | PASS |
| Restauración de respaldo de Neon en PG18 | PASS |
| `https://app.nonify.app/up` | 200 |
| Login y panel `/admin` | PASS |
| Sesión conservada tras reiniciar el contenedor app | PASS |
| Reconexión tras suspender el compute de Neon | PASS |
| Worker y scheduler sin errores | PASS |
| Latencia consulta VPS→Neon | 18,7–19,0 ms |

La prueba de carga contra Neon excedió el umbral de un minuto por la latencia de red; en PostgreSQL 18 local pasó en 1,16 s. No es un fallo de compatibilidad. Los 403 intermitentes observados durante las comprobaciones provinieron de la protección anti-bot de Cloudflare (error 1010) frente al cliente Python, no de Nonify.

### Retiro del PostgreSQL local

- Contenedor `nonify-prod-postgres-1` detenido, no eliminado.
- Volumen persistente anterior preservado. No se ejecutó `docker compose down -v` ni poda de volúmenes.
- Memoria disponible: de 427 MB a 474 MB; uso de contenedores: de ~77 MiB a ~32 MiB.

### Backups y recuperación

- Neon Free: 6 horas de historial, 1 snapshot manual, sin snapshots programados.
- Respaldo externo cifrado de Neon generado y restaurado con éxito en una base aislada (`users=1`, `roles=5`, `migrations=39`).
- El destino externo duradero sigue pendiente de autorización; la incorporación de clientes reales permanece bloqueada.
- RPO sin destino externo: hasta 6 horas. RTO: depende de un respaldo externo disponible.

### Rollback

Antes de nuevas escrituras: restaurar `app.env.pre-neon` y `compose.env.pre-neon`, y reiniciar PostgreSQL local. Después de escrituras en Neon: detener procesos, conciliar ambos estados y no descartar datos. Ambos estados se conservan.
