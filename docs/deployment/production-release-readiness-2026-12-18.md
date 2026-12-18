# Nonify — Production Release Readiness Report

**Fecha:** 2026-12-18 (America/Asuncion)  
**Alcance:** consolidación posterior a RC.2, Neon, Cloudflare, integración comercial, privacidad de avatares y preparación de producción.  
**Dictamen general:** **NO-GO para desplegar producción en este momento**. Las integraciones #5–#8 están preparadas en Draft PR y requieren autorización expresa, revisión/fusión secuencial y validaciones de staging/privacidad/backup antes de publicar una imagen o desplegar.

## 1. Commit candidato y ramas

- **`main` actual verificado:** `2db8f71f5a3569400f9cbdeaa09382189c34fda5` (merge del PR #4 `e9c60f5`, que preserva RC.2 `55beacc` y RC.1/assets de 017/019).
- **PR #4:** fusionado el 2026-12-18 con historial preservado; CI y Security de `main` en verde.
- **Tag `v0.1.0-rc.2`:** sin mover (`55beacc2190b6fbb2a3503687d33bda8be0cdf41`).
- **Candidato final:** será el `main` resultante de integrar **secuencialmente** los PR #5 a #8, cada uno actualizado sobre `main`, con CI y Security en verde. No existe aún un commit final de release ni etiqueta nueva.
- **Protección configurada en `main`:** required checks para Backend, Frontend, E2E, Compose/migraciones/Docker, Go vulnerabilities, JavaScript dependencies y Secret scan; sin force push ni borrado; `enforce_admins=false`.
- **CI/Security remotos:** Draft PRs #5 (`85d1b88`), #6 (`dd580a2`), #7 (`65cff2b`) y #8 (`56b1b4d`) con todos los checks en `SUCCESS`; `main` post-PR #4 en verde. Los PRs siguen en Draft sin fusionar.
- **GitHub environment `production`:** creado con política de rama protegida (`main`); sin revisores obligatorios adicionales en el plan actual y con `can_admins_bypass=true`. No reemplaza la aprobación humana del despliegue.

| Integración | Rama / PR | Worktree | Estado |
|---|---|---|---|
| RC.2 sobre `main` | PR #4 fusionado en `main` | `.worktrees/rc2-consolidation` | Fusionado; CI/Security verdes |
| Neon PostgreSQL 18 | `integration/neon-production` · Draft PR [#5](https://github.com/dployar/clubmas/pull/5) · head `85d1b88` | `.worktrees/neon-integration` | Listo para autorización; CI/Security verdes |
| Cloudflare / dominios | `integration/cloudflare-production` · Draft PR [#6](https://github.com/dployar/clubmas/pull/6) · head `dd580a2` | `.worktrees/cloudflare-integration` | Listo para autorización; CI/Security verdes |
| Comercial (leads/Turnstile) | `integration/commercial-production` · Draft PR [#8](https://github.com/dployar/clubmas/pull/8) · head `56b1b4d` | `.worktrees/commercial-integration` | Apilado sobre #5/#6; debe fusionarse después y actualizarse |
| Privacidad Cloudinary | `feat/cloudinary-avatar-privacy` · Draft PR [#7](https://github.com/dployar/clubmas/pull/7) · head `65cff2b` | `.worktrees/cloudinary-privacy` | Feature independiente; requiere revisión final y autorización |
| Reporte/planes de release | `docs/production-release-readiness` · Draft PR [#9](https://github.com/dployar/clubmas/pull/9) | `.worktrees/release-readiness` | Documentación; CI/Security verdes; sin fusión |

**Metodología aplicada:** merge con historial preservado, sin reescritura, sin force push, sin fusionar en paralelo ramas con ancestros compartidos; cambios locales del workspace raíz conservados sin sobrescribir (checksums verificados). Las ramas #5/#6 comparten base `2db8f71`; #8 se apiló sobre ellas y deberá rebasarse/actualizarse secuencialmente. No se modificó infraestructura real, DNS, credenciales, tag ni despliegue.

## 2. Matriz de conflictos y decisiones consolidadas

| Área | Conflicto / riesgo | Resolución |
|---|---|---|
| CI RC.2 | `main` moderno vs checks RC.2 | Base PG18 + Chromium/WebKit + artifacts + Security/Lighthouse; se sumaron Staticcheck, `test:frontend`, Compose/migraciones idempotentes/build local; `go test -race`. |
| Paquetes | Dependencias/scripts divergentes | Unión; Nuxt UI, Iconify Lucide, `@types/bun`, `test:frontend`; overrides de auditoría conservados; Bun 1.4.0 y lockfile congelado. |
| Diseño | Tokens Nonify alterados por RC.2 | Restaurados tokens canónicos de `docs/design-system.md`, `--ui-*` alineados, fuentes locales y Avatar/AvatarField preservados. |
| Horarios | Parsers JSON/línea y multilínea | Validación estricta servidor/cliente, soporte de múltiples franjas y preservación al reeditar; pruebas Go/frontend. |
| Neon | Cambios locales raíz vs rama | `DATABASE_DIRECT_URL` canónica + alias legado, `restore_*` por nombre o URL, cliente PG18, montaje PG18 correcto, secretos fuera de argv, alias directos vaciados en runtime, parche de rollback y excepción XII documentada. |
| Cloudflare | Nginx/SEO/017 y hosts | Maps públicos, 301 www conservando ruta/query en HTTP/HTTPS y assets, 308 HTTP→HTTPS, bloqueo de rutas privadas en apex, whitelist 017 completa, HSTS sin duplicar, canonical oficial, `PlatformURL` en todas las páginas, certificado de tres hosts y hook con rollback. |
| Comercial | 017 legal gates y Turnstile | Se preservó la única fuente legal (`resources/content/legal` + `approved`/`published_pages`); no se agregaron vistas legales paralelas ni sitemap legal. Turnstile exige ambas claves; honeypot oculto; consentimiento separado; dedup; cola tolerante a fallos; estados terminales protegidos; CSP amplía `challenges.cloudflare.com`. |
| Privacidad Cloudinary | Entrega pública y WebP con metadatos | Avatares personales nuevos `authenticated` servidos por ruta autorizada; logotipos de comercio públicos; WebP recodificado a PNG; `public_id` oculto en props/modelos; borrado authenticated con compatibilidad upload; throttle; validación de tipo; legados preservados. |
| Revisiones | Hallazgos de revisión independiente | Todos los bloqueantes/mayores encontrados fueron corregidos, recheck estático independiente sin bloqueantes/mayores residuales, y CI/Security remotos en verde en los heads finales de #5, #6, #7 y #8. |

## 3. Inventario de servicios y costos operativos

| Servicio | Estado / evidencia | Costo mensual previsto |
|---|---|---|
| DigitalOcean Droplet `nonify-01` | 1 vCPU, 1 GiB RAM, 25 GiB SSD, `nyc1`; producción `app.nonify.app` | USD 6,00 |
| Neon PostgreSQL 18 | Proyecto `Nonify-Prod`, rama `production`, PG18.7, plan Free; cutover documentado 2026-12-16 | USD 0,00 (límites Free: 6 h historial, 1 snapshot manual, 1 GB storage, 100 h cómputo/mes) |
| Cloudflare | Zona `nonify.app` pendiente/cuenta Dployar; reglas de borde preparadas; DNS productivo aún no cortado | USD 0,00 (Free Website) |
| Resend | Dominio `nonify.app` verificado; envío de prueba a `delivered@resend.dev`; buzones `hola@`/`beneficios@` por confirmar | USD 0,00 (Free: 100/día, 3000/mes) |
| Cloudinary | Credenciales separadas DEV/STAGING/PROD; producción con variables `*_PROD` presentes; dev usado en pruebas controladas | Costo del plan actual no verificado en este release; verificar límites/plan y evitar cargos no autorizados |
| GitHub | Repositorio público; Actions estándar gratuitos; protección de `main` y environment `production` configurados | USD 0,00 |
| WireGuard | Autogestionado en el Droplet; pendiente validación desde host operador | USD 0,00 de licencia |
| Backup externo cifrado | Destino duradero aún no autorizado; backup local/Neon cifrado verificado en la evidencia previa | USD 0,00 si se confirma destino existente; USD 5,00/mes Spaces solo con autorización |
| Staging | No aprovisionado; sin nueva infraestructura ni credenciales contratadas | No contratado (mantener apagado hasta autorización) |

**Tope aprobado:** USD 7,20/mes más impuestos (Droplet 6 + backup semanal opcional 1,20). Cualquier gasto adicional requiere autorización expresa.

## 4. Estado de variables de entorno (`.env.prod` auditado sin imprimir valores)

Auditoría de solo lectura sobre `/home/brite/repos/clubmas/.env.prod` (modo `0600`, 27 asignaciones). No se imprimieron secretos ni se modificó el archivo.

- **Presentes y correctas para producción:** `APP_ENV=production`, `APP_DEBUG=false`, `APP_TIMEZONE=America/Asuncion`, `APP_LOCALE=es`, `SESSION_SECURE_COOKIE=true`, `SESSION_SAME_SITE=lax`, sesión/caché/cola en base de datos, `DB_MAX_CONNECTIONS=5`, `MAIL_MAILER=resend`, `MAIL_FROM_ADDRESS=notificaciones@nonify.app`, `RESEND_API_KEY` presente, `CLOUDINARY_CLOUD_NAME_PROD`/`API_KEY_PROD`/`API_SECRET_PROD` presentes, Turnstile site/secret presentes.
- **Conexiones Neon:** `DATABASE_URL` pooled (host terminado en `-pooler`), `DATABASE_DIRECT_URL` directa, ambas con `sslmode=require` y `channel_binding=require`. En el Compose apilado las tres variables directas se fuerzan vacías en runtime, por lo que la app no recibe la credencial administrativa.
- **Observaciones a corregir antes del release (sin tocar credenciales ahora):**
  1. `.env.prod` define `APP_URL=https://nonify.app`. En Compose producción `APP_URL` se sobrescribe con `https://${NONIFY_HOST}` (`app.nonify.app`) y `NONIFY_PUBLIC_URL` debe definirse en el entorno de Compose como `https://nonify.app`. Confirmar que no se use `.env.prod` aislado con un `APP_URL` ambiguo y documentar la separación plataforma/apex.
  2. `DATABASE_DIRECT_URL` permanece en `.env.prod`; el Compose la vacía, pero la práctica de mínimo privilegio es mantenerla solo en el archivo de operador `.env.migration` (no presente en el workspace local; en el VPS se gestiona aparte).
  3. `GA4_ENABLED` y `GA4_MEASUREMENT_ID` ausentes: GA4 queda desactivado por defecto (correcto para este release). `CACHE_STORE` no está en `.env.prod` pero Compose lo fija en `database`; `AVATARS_DRIVER`/`CLOUDINARY_ROOT_FOLDER`/`CLOUDINARY_FOLDER_MODE` usan defaults del servicio (cloudinary/`nonify/production`/dynamic) compatibles con `APP_ENV=production`.
- **Secretos:** no se versionaron secretos; no se imprimieron valores en la auditoría; los cambios de credenciales requieren autorización expresa.

## 5. Migraciones pendientes y compatibilidad

- `main` (RC.2/017/019) contiene **40 migraciones**; el PR #8 comercial agrega **1** migración aditiva (`2026_12_16_000000_add_commercial_fields_to_commercial_leads`), total **41** en el candidato apilado.
- Evidencia local sobre PostgreSQL 18 descartable: **41 migraciones aplicadas**, segunda corrida `No pending migrations found.`, 36 tablas, columnas `position`/`source`/`marketing_consent` presentes y `avatar_cleanup_tasks` presente. El PR de privacidad de avatares (#7) no agrega migraciones.
- La evidencia de cutover de producción registra **39 migraciones** aplicadas el 2026-12-16. Por tanto, quedan **2 migraciones pendientes de aplicar en producción** (la tabla `avatar_cleanup_tasks` de 019 y los campos comerciales de leads) cuando se despliegue el candidato; **no se ejecutaron migraciones productivas en esta tarea**.
- La conexión directa (sin `-pooler`) se usa para migraciones/backup y la pooled para runtime; el script de despliegue pasa la directa explícitamente al comando `migrate --force` sin exponerla en `argv`.

## 6. Resultados de staging y validaciones

**Entorno real de staging:** no aprovisionado. No se contrató infraestructura ni se modificaron credenciales; falta un espacio aislado con dominio, base, credenciales Cloudinary staging, Resend de prueba y acceso VPN. El plan está en [`staging-integration-plan.md`](staging-integration-plan.md).

**Staging local aislado ejecutado (PostgreSQL 18 descartable, `APP_ENV=staging`, base separada `nonify_staging`, seed demo ficticio, `GA4` sin variables):**

- 41 migraciones aplicadas; segunda corrida sin pendientes.
- `db:seed --force demo` ejecutado sobre base descartable.
- `/up`, `/`, `/precios`, `/preguntas-frecuentes`, `/login`, `/robots.txt`, `/sitemap.xml`, `/llms.txt`: HTTP 200; sin etiquetas GA4 en HTML renderizado (0 coincidencias `googletagmanager`).
- `/empresas` y `/recursos`: 404 por defecto porque `published_pages` aún no incluye `commercial`/`resources` (comportamiento de gates de 017, no fallo).

**Cobertura automatizada del candidato (local + CI):**

| Área | Evidencia |
|---|---|
| Registro/autenticación/recuperación/invitaciones | Suites feature de auth, registro, recuperación, invitaciones y verificación; CI Backend en verde |
| Organizaciones/colaboradores/comercios/beneficios | Suites feature y E2E Chromium/WebKit |
| Cupones/QR/canjes/concurrencia | Suites feature/integration/performance, incluyendo canje concurrente y duplicado |
| Suscripciones/facturación | Suites billing/pricing/pilot; E2E de precios |
| Leads/notificaciones/worker | Suites comercial (honeypot, dedup, consentimiento, Turnstile, resiliencia de cola); worker/scheduler validados por configuración CI y cola database |
| Avatares | Suites 019 + privacidad (#7) + Playwright avatar UI desktop/mobile con memoria; live Cloudinary queda opt-in |
| Accesibilidad/móvil | axe WCAG 2.2 AA, viewports Chromium y WebKit 390 en CI |
| Seguridad | govulncheck, bun audit, secret scan, actionlint, headers/CSP, revisión independiente |

**Limitaciones honestas:** la validación de staging no ejercitó credenciales reales de Cloudinary staging ni envíos reales de Resend (prohibido usar producción/enviar correos reales sin autorización); el worker/scheduler productivo y el corte DNS/Turnstile real quedan para la ventana autorizada.

## 7. Estado de backups y rollback

- **Neon Free:** historial de 6 horas (hasta 1 GB de cambios), 1 snapshot manual, sin snapshots programados; no hay SLA de disponibilidad.
- **Backups verificados previamente (documentación de cutover):** respaldo cifrado con `age` del PostgreSQL local y de Neon, restaurado en base aislada con recuentos verificados. El destino externo duradero y su retención siguen **pendientes de autorización**; sin él RPO puede llegar a 6 horas y RTO depende de un respaldo externo disponible.
- **Estado actual:** no se creó ni restauró ningún backup productivo en esta tarea; no se ejecutaron operaciones destructivas ni se eliminó el volumen local anterior.
- **Procedimiento de rollback preparado:**
  1. `docker/scripts/rollback-production.sh` restaura `compose.env.previous`, valida que no use `latest`, vuelve a levantar `app`, `worker`, `scheduler` y `nginx`, y verifica `/up` y `https://<host>/up`.
  2. `deploy-production.sh` valida manifiesto/digest, hace backup opcional por conexión directa, migra con conexión directa, actualiza servicios y revierte configuración/imagen si falla el arranque o health check.
  3. Si una migración ya se aplicó y la imagen anterior no es compatible con el esquema nuevo, el rollback automático **no** restaura datos: detener procesos, restaurar el último backup verificado en una base `restore_*` de Neon, conciliar escrituras y cambiar el destino solo con autorización; conservar la base actual.
- **Imagen actualmente desplegada registrada en documentación:** `nonify-core:v0.1.0-rc.1`, Image ID `sha256:ef2206af96798ff3868b72c0164d7c0e705bf7162bb5fd80dd1c2b04d8deb3fd`, sobre el commit `ff85f4e`. No se publicó imagen nueva en GHCR ni se ejecutó despliegue.
- **Workflows de release:** `docker-release.yml` es exclusivamente manual (`workflow_dispatch` + `confirm=PUBLISH` + validación de versión/commit); `deploy-production.yml` es manual (`workflow_dispatch` + `authorized=APPROVED` + environment `production` + emisión de manifiesto, sin SSH al VPS). No se dispararon.

## 8. SEO, URLs indexables y Search Console/Bing

El inventario y procedimiento operativo están en [`search-console-bing-plan.md`](search-console-bing-plan.md). Resumen según el código de 017:

| URL pública | Disponible por defecto | Indexable / sitemap | Condición para habilitar |
|---|---|---|---|
| `https://nonify.app/` | Sí | Sí / Sí | Publicada |
| `https://nonify.app/empresas` | No (404) | No / No | `published_pages` debe incluir `commercial` (aprobación editorial) |
| `https://nonify.app/comercios` | No (404) | No / No | Igual que `/empresas` |
| `https://nonify.app/colaboradores` | No (404) | No / No | Igual que `/empresas` |
| `https://nonify.app/precios` | Sí (200) | No: `noindex, nofollow` / No | Excepción editorial; requiere aprobación del contenido/metadatos para indexarse |
| `https://nonify.app/preguntas-frecuentes` | Sí | Sí / Sí | Publicada |
| `https://nonify.app/recursos` | No (404) | No / No | `published_pages` debe incluir `resources`; artículos además requieren `approved` |
| `/privacidad`, `/terminos` | No (404) | No / No | Documentos legales con `approved=false`; no publicar sin aprobación legal expresa |
| `/contacto` (PR #8) | Sí (200) | No (`noindex, follow`) / No | Página de contacto operativa, fuera de sitemap |
| `/robots.txt`, `/sitemap.xml`, `/llms.txt` | Sí | discovery | No incluir páginas privadas/noindex/legales no aprobadas en sitemap |

**GA4 permanece desactivado** y no se incluyó en el sitemap ni en planes de medición de este release. `NONIFY_PUBLIC_URL` debe configurarse como `https://nonify.app` al habilitar el apex; los hosts privados (`app.nonify.app` paneles, login, `/up`, `/mcp`) no deben enviarse a indexación.

## 9. Riesgos residuales y bloqueadores

### Bloqueadores para producción (NO-GO)

1. **Autorizaciones pendientes:** los PR #5–#8 son Draft y no están fusionados; no se autorizó publicación de imagen GHCR, tag nuevo ni despliegue.
2. **Staging real:** falta entorno aislado autorizado (base propia, dominio, VPN, credenciales Cloudinary staging, Resend de prueba) y ejecutar la validación integral con esas credenciales; no se contrató ni modificó infraestructura.
3. **Backup externo duradero:** no hay destino externo autorizado con retención y restauración completa verificada; sin esto no habilitar clientes reales.
4. **Cloudinary / privacidad:** el PR #7 resuelve la entrega privada y metadatos WebP en código, pero faltan garantías operativas/contractuales del proveedor (región, DPA, retención/eliminación efectiva) y aprobación de privacidad; los recursos legados `clubmas/...` no se migraron ni eliminaron (correcto) y deben evaluarse antes de producción.
5. **Legal:** `/privacidad` y `/terminos` siguen en borrador (`approved=false`); no publicar documentos legales sin revisión y aprobación expresa. La política/cookies y matrices legales deben alinearse con Turnstile/Cloudinary/Neon antes de clientes reales.
6. **Correo y Turnstile reales:** confirmar buzones `hola@nonify.app` y `beneficios@nonify.app`, y validar token Turnstile válido/inválido en el dominio desplegado (sin enviar correos a prospectos reales en pruebas).
7. **Cloudflare/DNS:** la zona y reglas están pendientes/preparadas; antes del corte actualizar la regla que redirige rutas públicas al host de aplicación, emitir/validar certificado de tres hosts (`cloudflare-fullchain.pem`/`cloudflare-privkey.pem`), validar Full (strict), 301/308, caché privada y HSTS. No se modificó DNS productivo.
8. **Environment `production`:** el environment existe con política de rama protegida, pero sin revisores obligatorios adicionales en el plan actual; el input `APPROVED` es manual y los administradores pueden saltar la protección. Requiere control operativo humano y, si el plan lo permite, revisores/protección adicional antes de confiar en el gate.
9. **Configuración `.env.prod`:** revisar `APP_URL` (apex vs app), retirar `DATABASE_DIRECT_URL` del archivo de runtime y confirmar `NONIFY_PUBLIC_URL`/hosts en Compose; no se modificó por restricción de credenciales.
10. **Secretos/operación:** falta validación del túnel WireGuard desde el equipo operador, destino de backups, y revisión de logs/health checks productivos en la ventana de despliegue.

### Riesgos residuales / observaciones no bloqueantes inmediatos

- Las ramas #5–#8 comparten ancestros; **no fusionar en paralelo**. Orden recomendado: #5 Neon → #6 Cloudflare → #8 Comercial (rebase/merge) → #7 Privacidad (rebase verificando `routes/web.go`/modelos/tests). Tras cada fusión, esperar CI/Security de `main` antes de continuar.
- `GA4` desactivado por defecto; no activar en este release. MCP permanece fuera del release (T072/SC-010 pendientes).
- Cambios locales del workspace raíz (Neon/config/tooling) permanecen intactos y fuera de las ramas; no se integraron automáticamente.
- Cloudinary staging/live y envíos Resend reales no se ejecutaron; las pruebas usan memoria/log y las live son opt-in.
- El volumen PostgreSQL local anterior se conserva; no ejecutar `docker compose down -v` ni poda.

## 10. Dictamen

**NO-GO para producción hoy.** Las integraciones están preparadas y verificadas localmente y en Draft PRs con CI/Security corregidos, pero la autorización de fusión, el entorno de staging real, el backup externo verificado, las garantías legales/Cloudinary, el corte controlado de Cloudflare/DNS y la validación productiva siguen pendientes.

**GO para el siguiente tramo controlado, con autorización expresa:** fusionar secuencialmente #5 → #6 → #8 → #7 tras revisar los heads finales y CI/Security; luego ejecutar staging aislado, completar backup externo y aprobaciones legales/privacidad, configurar protecciones y recién entonces construir/publicar la imagen definitiva y desplegar. No publicar GHCR, no mover etiquetas y no desplegar sin nueva autorización expresa.
