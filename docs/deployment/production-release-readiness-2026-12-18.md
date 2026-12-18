# Nonify — Production Release Readiness Report

**Fecha:** 2026-12-18 (America/Asuncion)
**Alcance:** consolidación final posterior a RC.2, Neon, Cloudflare, integración comercial, privacidad de avatares y preparación de producción.
**Dictamen general:** **GO para la consolidación en `main`** (integraciones #5, #6, #8 y #7 fusionadas secuencialmente con CI y Security en verde). **NO-GO para desplegar producción** hasta la autorización final y el cierre de los bloqueadores operativos (backup externo duradero, staging real, garantías Cloudinary/privacidad, legal, correo/Turnstile reales y corte DNS).

## 1. Commit candidato y ramas

- **`main` de referencia inicial:** `2db8f71f5a3569400f9cbdeaa09382189c34fda5` (merge del PR #4, que preserva RC.2 `55beacc`).
- **`main` consolidado antes de este PR (#9):** `654b2f153e1de3aba1e8931658dd91f4be8f134e`.
- **Tag `v0.1.0-rc.2`:** sin mover (`55beacc2190b6fbb2a3503687d33bda8be0cdf41`). No se creó ni movió ninguna etiqueta.
- **Candidato de release propuesto:** `v0.1.0-rc.3` (no creado todavía).
- **Protección configurada en `main`:** required checks para Backend, Frontend, E2E, Compose/migraciones/Docker, Go vulnerabilities, JavaScript dependencies y Secret scan; `strict=true` (rama actualizada obligatoria); sin force push ni borrado; `enforce_admins=false`; sin revisores obligatorios en el plan actual.
- **CI/Security remotos:** verdes en `main` tras cada fusión (`16d025f`, `4fa1eff`, `56e39a7`, `654b2f1`). Este PR #9 solo agrega documentación.

| Integración | Rama / PR | Worktree | Estado |
|---|---|---|---|
| Neon PostgreSQL 18 | `integration/neon-production` · PR [#5](https://github.com/dployar/clubmas/pull/5) | `.worktrees/neon-integration` | **Fusionado** en `main` como `16d025f`; CI/Security verdes |
| Cloudflare / dominios | `integration/cloudflare-production` · PR [#6](https://github.com/dployar/clubmas/pull/6) | `.worktrees/cloudflare-integration` | **Fusionado** en `main` como `4fa1eff`; CI/Security verdes |
| Comercial (leads/Turnstile) | `integration/commercial-production` · PR [#8](https://github.com/dployar/clubmas/pull/8) | `.worktrees/commercial-integration` | **Fusionado** en `main` como `56e39a7`; CI/Security verdes |
| Privacidad Cloudinary | `feat/cloudinary-avatar-privacy` · PR [#7](https://github.com/dployar/clubmas/pull/7) | `.worktrees/cloudinary-privacy` | **Fusionado** en `main` como `654b2f1`; CI/Security verdes |
| Reporte/planes de release | `docs/production-release-readiness` · PR [#9](https://github.com/dployar/clubmas/pull/9) | `.worktrees/release-readiness` | Este documento; cierre documental |

**Metodología aplicada:** integración estrictamente secuencial #5 → #6 → #8 → #7 → #9, cada rama actualizada contra `main` mediante merge commit (sin rebase ni force push), historial preservado, required checks esperados antes de cada fusión, y CI/Security de `main` verificados después de cada merge. Los worktrees originales y los cambios locales del workspace raíz se conservaron sin sobrescribir.

## 2. Preservación funcional

El candidato consolidado incluye: core de Nonify, Nuxt UI, SEO/GEO de 017, optimización móvil, Cloudinary CRUD, privacidad de avatares, Neon PostgreSQL 18, Cloudflare/Nginx, Resend, Turnstile, landing comercial, precios/calculadora, gestión de leads, CI/Security y worker/scheduler. **MCP queda fuera del release** (permanece en su rama separada). **GA4 permanece desactivado.**

## 3. Matriz de conflictos y decisiones consolidadas

| Área | Conflicto / riesgo | Resolución |
|---|---|---|
| Neon | Cambios locales raíz vs rama | `DATABASE_DIRECT_URL` canónica + alias legado, `restore_*` por nombre o URL, cliente PG18, montaje PG18 correcto, secretos fuera de `argv`, URL directa vaciada en runtime, parche de rollback y excepción XII documentada. |
| Cloudflare | Nginx/SEO/017 y hosts | Maps públicos, 301 de `www` conservando ruta/query, 308 HTTP→HTTPS, bloqueo de rutas privadas en el apex, whitelist 017, HSTS sin duplicar, canonical oficial, `PlatformURL` en todas las páginas, certificado de tres hosts y hook con rollback. |
| Comercial | Gates legales de 017 y Turnstile | Se preservó la única fuente legal (`resources/content/legal` + `approved`/`published_pages`). Turnstile exige ambas claves; honeypot oculto; consentimiento separado; deduplicación de 10 minutos; persistencia del lead antes de encolar correos; cola tolerante a fallos; estados terminales protegidos; CSP amplía `challenges.cloudflare.com`. |
| Privacidad Cloudinary | Entrega pública y WebP con metadatos | Avatares personales `authenticated` servidos por ruta autorizada; logos de comercio públicos; WebP recodificado a PNG; `public_id` oculto; borrado `authenticated` con compatibilidad `upload`; throttle; validación de tipo; legados preservados; `Cache-Control: private` y `Vary: Cookie`. |
| Revisiones | Hallazgos de revisión independiente | Los bloqueantes/mayores encontrados fueron corregidos; recheck estático sin bloqueantes residuales; CI/Security verdes en los heads finales. |

## 4. Estado de variables de entorno (`.env.prod` auditado sin imprimir secretos)

Auditoría de solo lectura sobre `.env.prod` (modo `0600`, 27 asignaciones). No se imprimieron secretos ni se modificó el archivo.

- **Correctas para producción:** `APP_ENV=production`, `APP_DEBUG=false`, `APP_TIMEZONE=America/Asuncion`, `APP_LOCALE=es`, `SESSION_SECURE_COOKIE=true`, `SESSION_SAME_SITE=lax`, sesión/caché/cola en base de datos, `DB_MAX_CONNECTIONS=5`, `MAIL_MAILER=resend`, `MAIL_FROM_ADDRESS=notificaciones@nonify.app`, `RESEND_API_KEY` presente, `CLOUDINARY_CLOUD_NAME_PROD`/`API_KEY_PROD`/`API_SECRET_PROD` presentes, Turnstile site/secret presentes.
- **Conexiones Neon:** `DATABASE_URL` pooled (host terminado en `-pooler`), `DATABASE_DIRECT_URL` directa, ambas con `sslmode=require` y `channel_binding=require`. El Compose fuerza las variables directas a vacío en runtime, por lo que app, worker y scheduler no reciben la credencial administrativa.
- **Correcciones preparadas (no aplicadas al archivo efectivo sin autorización):**
  1. `APP_URL` está en `https://nonify.app`; debe quedar `APP_URL=https://app.nonify.app` (plataforma) y `NONIFY_PUBLIC_URL=https://nonify.app` (apex público). El Compose de producción ya sobrescribe `APP_URL` con `https://${NONIFY_HOST}`.
  2. `DATABASE_DIRECT_URL` no debe permanecer en el entorno de runtime: se preparó `.env.migration` local (modo `600`, ignorado por Git) para uso exclusivo del operador en migraciones y backups.
  3. `NONIFY_HOST`, `NONIFY_PUBLIC_HOST`, `NONIFY_WWW_HOST`, `NONIFY_PUBLIC_URL` y `NONIFY_TLS_DIR` no viven en `.env.prod`: pertenecen al entorno de Compose/operador. Confirmar sus valores en el VPS antes del despliegue.
  4. `AVATARS_DRIVER`, `CLOUDINARY_ROOT_FOLDER` y `CLOUDINARY_FOLDER_MODE` no están definidas; el servicio usa defaults seguros (`cloudinary`, `nonify/production`, `dynamic`) compatibles con `APP_ENV=production`. `CLOUDINARY_FOLDER_MODE` debe confirmarse contra la cuenta real (dynamic vs fixed).
  5. `GA4_ENABLED`/`GA4_MEASUREMENT_ID` ausentes: GA4 desactivado (correcto para este release).
- **Secretos:** no se versionaron secretos; no se imprimieron valores; cualquier rotación requiere autorización expresa.

## 5. Migraciones y compatibilidad

- Inventario consolidado: **41 migraciones** registradas (40 previas + 1 comercial), más `migrations.go` como registro.
- **Validación independiente ejecutada en PostgreSQL 18.7 desechable:**
  - Instalación desde cero: **41 migraciones aplicadas**.
  - Segunda ejecución: `No pending migrations found.` (idempotente).
  - Actualización desde el esquema RC.2: 39 migraciones del worktree `v0.1.0-rc.2` aplicadas, luego **2 migraciones nuevas** (`commercial_leads` y `avatar_cleanup_tasks`) y segunda ejecución sin pendientes.
  - Esquema resultante: **36 tablas**; columnas `position`, `source` y `marketing_consent` presentes en `commercial_leads`.
- La evidencia de cutover productivo registra **39 migraciones** aplicadas el 2026-12-16; por tanto quedan **2 pendientes** en producción al desplegar este candidato. **No se ejecutaron migraciones productivas.**
- Conexión directa (sin `-pooler`) para migraciones/backup y pooled para runtime; `deploy-production.sh` pasa la directa explícitamente a `app migrate --force`.

## 6. Staging y validaciones

**Staging real:** no aprovisionado. No se contrató infraestructura ni se modificaron credenciales. El plan está en [`staging-integration-plan.md`](staging-integration-plan.md).

**Staging local aislado ejecutado previamente (PostgreSQL 18 descartable, `APP_ENV=staging`, base `nonify_staging`, seed demo ficticio):** 41 migraciones y segunda corrida sin pendientes; `/up`, `/`, `/precios`, `/preguntas-frecuentes`, `/login`, `/robots.txt`, `/sitemap.xml`, `/llms.txt` con HTTP 200; sin etiquetas GA4; `/empresas` y `/recursos` con 404 por gates de `published_pages`.

**Cobertura automatizada del candidato (local + CI):** auth/registro/recuperación/invitaciones; organizaciones/colaboradores/comercios/beneficios; cupones/QR/canjes/concurrencia y duplicados; suscripciones/facturación; leads/notificaciones/worker (honeypot, dedup, consentimiento, Turnstile, resiliencia de cola); avatares (019 + privacidad #7 + Playwright desktop/mobile con memoria); accesibilidad WCAG 2.2 AA en Chromium/WebKit; govulncheck, bun audit, secret scan y actionlint.

**Limitaciones honestas:** no se ejercitaron credenciales reales de Cloudinary staging ni envíos reales de Resend; el worker/scheduler productivo y el corte DNS/Turnstile real quedan para la ventana autorizada.

**Imagen candidata local (no publicada):**

- Construida desde el código consolidado con `docker build --platform linux/amd64`.
- Referencia local: `nonify-core:candidate-654b2f1`.
- Image ID: `sha256:8eea336dc390ccf45a5806014b1360c35765061db7e5f6e7361a2a4cac168340`.
- Arquitectura: `linux/amd64`; tamaño: 20 655 178 bytes.
- Inicio de `app`: `/up` responde HTTP 200 (healthcheck `wget` del Compose).
- Inicio de `worker`: `Processing jobs from database:default`.
- Inicio de `scheduler`: `Running scheduled tasks every minute`.
- Plantilla Nginx de producción renderizada y validada con `nginx -t` (sintaxis OK, certificado de prueba autofirmado).
- Sin archivos `.env` embebidos en la imagen; dependencias y vulnerabilidades cubiertas por `govulncheck`, `bun audit` y secret scan de CI (verdes).
- **No se publicó en GHCR** ni se creó etiqueta.

## 7. Backup y recuperación

- **Procedimiento validado de forma ejecutable en PostgreSQL 18 desechable:**
  1. `pg_dump --format=custom --no-owner --no-privileges` mediante conexión directa y cliente `postgres:18-alpine` (`docker/scripts/postgres.sh backup ARCHIVE`).
  2. Cifrado simétrico AES-256-CBC con PBKDF2 (clave en archivo `600`) y checksum SHA-256 del dump y del archivo cifrado.
  3. Round-trip de descifrado verificado byte a byte (mismo SHA-256).
  4. Restauración en base aislada `restore_*` (`postgres.sh restore`): conteos de filas idénticos y restricciones PK/FK/UNIQUE/NOT NULL preservadas.
- **Destino externo duradero:** aún **no autorizado**. No se contrató DigitalOcean Spaces ni otro servicio. Sin destino externo, el RPO depende del historial de Neon Free (6 h) y el RTO de un respaldo disponible. **Se requiere autorización del destino antes de producción.**
- **Neon Free:** 6 h de historial, 1 snapshot manual, 1 GB de almacenamiento, 100 h de cómputo/mes, sin SLA.
- **Rollback:** `rollback-production.sh` restaura `compose.env.previous`, valida que no use `latest` y levanta `app`/`worker`/`scheduler`/`nginx`; si una migración ya se aplicó y la imagen anterior no es compatible, se restaura el último backup verificado en `restore_*` y se concilia con autorización. Imagen actualmente desplegada registrada: `nonify-core:v0.1.0-rc.1` (`sha256:ef2206af…`), commit `ff85f4e`.

## 8. Cloudflare, Nginx, Cloudinary, Resend y Turnstile

- **Cloudflare/Nginx:** la configuración consolidada está en `main` (`docker/nginx.production.conf.template`, `docs/deployment/cloudflare-configuration.md`): 301 de `www` a apex, 308 HTTP→HTTPS, certificado para los tres hosts, bloqueo de rutas privadas en el apex, CSP y HSTS. **No se modificó DNS ni reglas productivas.** El corte y la validación de Full (strict) quedan para la ventana autorizada.
- **Cloudinary:** privacidad implementada y fusionada (#7). Región, plan, límites, DPA y políticas de eliminación **no confirmados**; no se realizaron escrituras en producción, ni migración/eliminación de imágenes.
- **Resend:** dominio `nonify.app` verificado y prueba entregada a `delivered@resend.dev` según evidencia previa. Confirmación pendiente: si `hola@nonify.app` y `beneficios@nonify.app` son buzones, alias o recepción programática; SPF/DKIM/DMARC. No se modificó DNS/MX ni se enviaron correos a prospectos reales.
- **Turnstile:** site/secret presentes; verificación server-side implementada (invalid-input-response comprobado). La prueba con token válido requiere el formulario desplegado en el dominio real.

## 9. Legal, URLs indexables y Search Console/Bing

Los documentos legales permanecen con `approved=false`; no se publicaron ni se aprobaron metadatos. El inventario y procedimiento están en [`search-console-bing-plan.md`](search-console-bing-plan.md).

| URL pública | Disponible por defecto | Indexable / sitemap | Condición para habilitar |
|---|---|---|---|
| `https://nonify.app/` | Sí | Sí / Sí | Publicada |
| `/empresas`, `/comercios`, `/colaboradores` | No (404) | No / No | `published_pages` debe incluir `commercial` (aprobación editorial) |
| `/precios` | Sí (200) | No (`noindex, nofollow`) / No | Excepción editorial; requiere aprobación de contenido/metadatos |
| `/preguntas-frecuentes` | Sí | Sí / Sí | Publicada |
| `/recursos` | No (404) | No / No | `published_pages` debe incluir `resources`; artículos requieren `approved` |
| `/privacidad`, `/terminos` | No (404) | No / No | Documentos legales `approved=false`; no publicar sin aprobación expresa |
| `/contacto` | Sí (200) | No (`noindex, follow`) / No | Página operativa, fuera de sitemap |
| `/robots.txt`, `/sitemap.xml`, `/llms.txt` | Sí | discovery | No incluir páginas privadas/noindex/legales no aprobadas |

**GA4 permanece desactivado.** `NONIFY_PUBLIC_URL` debe ser `https://nonify.app` al habilitar el apex; los hosts privados (`app.nonify.app`, paneles, login, `/up`, `/mcp`) no deben enviarse a indexación.

## 10. Seguridad de despliegue

- `docker-release.yml`: exclusivamente manual (`workflow_dispatch`, `confirm=PUBLISH`, validación semver y de commit; sin disparo por tag).
- `deploy-production.yml`: exclusivamente manual (`workflow_dispatch`, `authorized=APPROVED`, environment `production`, manifiesto inmutable; sin SSH al VPS).
- **Limitación del plan GitHub:** no hay revisores obligatorios y `can_admins_bypass=true`. Los inputs `PUBLISH`/`APPROVED` **no equivalen a una aprobación independiente de seguridad**; requieren control humano y, si el plan lo permite, revisores/protección adicional. No se disparó ninguno de los dos workflows.

## 11. Costos

| Servicio | Estado | Costo mensual previsto |
|---|---|---|
| Droplet `nonify-01` | 1 vCPU, 1 GiB, 25 GiB, `nyc1` | USD 6,00 |
| Neon PostgreSQL 18 | Plan Free | USD 0,00 |
| Cloudflare | Free Website | USD 0,00 |
| Resend | Free (100/día, 3000/mes) | USD 0,00 |
| Cloudinary | Plan actual no verificado en este release | Verificar límites/plan |
| GitHub | Repositorio público; Actions estándar | USD 0,00 |
| WireGuard | Autogestionado | USD 0,00 |
| Backup externo | Destino no autorizado | USD 0,00–1,20 si existe destino; USD 5,00/mes Spaces solo con autorización |
| Staging | No aprovisionado | No contratado |

**Tope aprobado:** USD 7,20/mes más impuestos. Cualquier gasto adicional requiere autorización expresa. No se contrataron servicios.

## 12. Riesgos residuales y bloqueadores

### Bloqueadores para producción (NO-GO)

1. **Autorización final:** no se autorizó publicación de imagen GHCR, tag nuevo ni despliegue.
2. **Staging real:** falta entorno aislado autorizado (base, dominio, VPN, credenciales Cloudinary staging, Resend de prueba) y la validación integral con esas credenciales.
3. **Backup externo duradero:** sin destino autorizado con retención y restauración completa verificada.
4. **Cloudinary/privacidad:** faltan garantías operativas/contractuales (región, DPA, retención/eliminación) y aprobación de privacidad; legados sin migrar (correcto).
5. **Legal:** `/privacidad` y `/terminos` en borrador; matrices legales/cookies deben alinearse con Turnstile/Cloudinary/Neon.
6. **Correo/Turnstile reales:** confirmar buzones `hola@`/`beneficios@`, SPF/DKIM/DMARC y token válido/inválido en el dominio desplegado.
7. **Cloudflare/DNS:** corte pendiente, certificado de tres hosts, Full (strict), caché privada y HSTS por validar.
8. **Environment `production`:** sin revisores obligatorios en el plan actual y con bypass de administradores.
9. **Configuración:** aplicar `APP_URL=https://app.nonify.app`, `NONIFY_PUBLIC_URL=https://nonify.app`, retirar `DATABASE_DIRECT_URL` del runtime y confirmar hosts de Compose.
10. **Operación:** validar WireGuard desde el equipo operador y el destino de backups.

### Riesgos residuales / observaciones

- `GA4` desactivado; MCP fuera del release.
- Cambios locales del workspace raíz conservados y fuera de las ramas.
- Cloudinary staging/live y envíos Resend reales no ejecutados (las pruebas usan memoria/log y las live son opt-in).
- El volumen PostgreSQL local anterior se conserva; no ejecutar `docker compose down -v` ni poda.

## 13. Runbook de despliegue (resumen operativo)

1. Verificar acceso WireGuard al VPS y registrar el estado actual (`docker compose ps`, imagen/digest en uso, `compose.env.previous`).
2. Ejecutar backup cifrado por conexión directa (`docker/scripts/postgres.sh backup`), calcular SHA-256 y verificar restauración en `restore_*` aislado.
3. Publicar imagen inmutable en GHCR con `docker-release.yml` (`confirm=PUBLISH`, versión semver existente) solo con autorización.
4. Preparar variables del operador (`.env.migration` para directa; `.env.prod` para runtime) sin imprimir secretos.
5. Abrir ventana de mantenimiento si corresponde y anunciar.
6. Ejecutar migraciones con la conexión directa (`app migrate --force`); detener ante cualquier error.
7. Desplegar `app`, `worker` y `scheduler` con la imagen/digest aprobados; luego `nginx`.
8. Aplicar/verificar configuración Cloudflare/Nginx (Full strict, HSTS, redirecciones, caché privada).
9. Health checks `/up` locales y `https://app.nonify.app/up`.
10. Smoke tests: login, paneles, cupones/QR, leads, avatares, precios, landing.
11. Validar Cloudinary (entrega privada), Resend (prueba controlada) y Turnstile (token válido/inválido).
12. Verificar SEO: sitemap, robots, llms.txt, canonicals y ausencia de GA4.
13. Monitorear logs, errores, colas y métricas tras la ventana.
14. **Rollback:** restaurar `compose.env.previous` y `rollback-production.sh`; si el esquema ya cambió, restaurar el backup verificado en `restore_*`, conciliar escrituras y cambiar el destino solo con autorización. Criterios de interrupción: health check fallido, migración con error, pérdida de datos, errores 5xx sostenidos o fallo de entrega de avatares/correo.

## 14. Dictamen

**GO para la consolidación:** los PR #5, #6, #8 y #7 fueron fusionados secuencialmente en `main` con historial preservado, sin force push, con required checks y CI/Security en verde; #9 cierra la documentación.

**NO-GO para desplegar producción hoy:** persisten los bloqueadores operativos, legales y de garantías de proveedores enumerados en la sección 12. Se requiere **una única autorización final** del operador antes de ejecutar operaciones productivas (migraciones, DNS, publicación GHCR, tag o despliegue). No publicar GHCR, no mover etiquetas y no desplegar sin esa autorización.
