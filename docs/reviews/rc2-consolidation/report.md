# Consolidación RC.2 sobre `main`

- **Rama de integración**: `integration/rc2-consolidation`
- **Base `main`**: `364e3a2c6081024a5c311b75d263305045acc44a`
- **Origen RC.2**: `chore/v0.1.0-rc.2` / `55beacc2190b6fbb2a3503687d33bda8be0cdf41`
- **Estrategia**: merge con historial preservado (`--no-ff`), sin reescribir la rama RC.2 ni mover la etiqueta `v0.1.0-rc.2`.
- **Alcance**: únicamente consolidación, conflictos, verificación y correcciones de regresión detectadas por revisión independiente. No incluye merge final a `main`, despliegue, publicación de imágenes GHCR ni activación de servicios pagos.

## Matriz de conflictos y resoluciones

| Archivo | Conflicto | Resolución |
|---|---|---|
| `.github/workflows/ci.yml` | `main` tenía CI moderno (PostgreSQL 18, `AVATARS_DRIVER=memory`, Chromium + WebKit, seed ficticio, accesibilidad, artifacts, Security/Lighthouse); RC.2 sumaba Staticcheck, pruebas de frontend y validación de Compose/migraciones/Docker. | Se conservó la base de `main` y se agregaron job/step de Staticcheck, `bun run test:frontend`, job `validation` con Compose, doble migración idempotente sobre PostgreSQL 18 y build Docker local sin publicación. `go test` usa `-race` para alinear CI y runbook. |
| `package.json` | Dependencias y scripts unidos. | Unión: se conservaron Playwright/axe y Node types; se agregaron `@nuxt/ui`, `@iconify-json/lucide`, `@types/bun` y `test:frontend`; se mantuvieron overrides de auditoría. |
| `tsconfig.json` | Configuración estricta y array de `types`/`include`. | Unión con `strict: true`, types `vite/client`, `node`, `bun` e inclusión de `tests/frontend/**/*.ts` además de E2E. |
| `bun.lock` | Lockfile divergente. | Se partió del lockfile de `main` y se regeneró con `bun install` (Bun 1.4.0) para conservar overrides (2.5.0 / 8.23.0) y auditoría limpia; `bun install --frozen-lockfile` verificado. |

## Decisiones técnicas y correcciones de integración

- **Sistema de diseño Nonify**: se conservaron tokens canónicos de `docs/design-system.md` (`#f8f7ff`, `#f3f0ff`, `#39255c`, `#716581`, `#e4def2`), tipografías locales, Avatar/AvatarField y layouts; al integrar Nuxt UI se eliminó la deriva de tokens de RC.2 y se alinearon las variables `--ui-*` con la paleta Nonify.
- **Publicación y despliegue seguros**: `docker-release.yml` quedó solo `workflow_dispatch` con `confirm=PUBLISH`, validación de etiqueta semver y coincidencia con el commit seleccionado; `deploy-production.yml` exige `authorized=APPROVED` y environment `production`, y solo emite un manifiesto. El disparo automático por tag quedó deshabilitado.
- **Respaldo Neon/PostgreSQL 18**: `docker/scripts/postgres.sh` usa cliente efímero `postgres:18-alpine`, coherente con el PostgreSQL 18 de CI y el destino documentado; se actualizaron runbooks.
- **Horarios comerciales**: el editor visual conserva el formato JSON almacenado; el backend valida todos los horarios (JSON estricto o formato legado por líneas). Se agregó soporte de múltiples franjas separadas por coma por día en backend, parser frontend y preservación al reeditar sin modificar el día; si el usuario edita explícitamente el horario de ese día, el editor visual lo normaliza a una franja simple. La precarga por defecto de lunes a viernes 08:00–18:00 en altas nuevas es un cambio intencional de UX de RC.2.
- **Regresiones de la migración Nuxt UI corregidas**: import de `currencyLabel` movido dentro de `<script setup>` en `Admin/Subscriptions/Form.vue`; filtro de tipo en `Beneficiary/Benefits/Index.vue` usa `benefitTypeLabels`.
- **Estabilidad E2E de avatar**: `tests/e2e/avatar-ui.spec.ts` espera de forma determinista la respuesta de subida, el estado de éxito, el input habilitado y la primera carga, sin reducir cobertura.
- **Revisión independiente**: dos ejes (estándares/constitución y especificaciones) revisaron la integración; los hallazgos bloqueantes/mayores/menores fueron corregidos y verificados en segunda pasada. No quedaron hallazgos abiertos.

## Dependencias finales agregadas

- `@nuxt/ui` `^4.13.3` (dependencia)
- `@iconify-json/lucide` `1.2.80` (dev)
- `@types/bun` `^1.4.5` (dev)
- `bun@1.4.0` como `packageManager`; lockfile congelado verificado.
- `go.mod`/`go.sum` sin cambios respecto de `main`.

## Capturas y comparación visual

Capturas nuevas en `docs/reviews/rc2-consolidation/{desktop,mobile}/`:
homepage, precios, login, panel colaborador, beneficios, cupones, cupón/QR, perfil con avatar (subida/confirmación/eliminación), panel organización, panel comercio y escaneo de cupones del comercio.

Comparación contra `main` ejecutado con la misma base de datos demo:
- Homepage escritorio y móvil: **idéntico píxel a píxel** contra la build de `main`.
- Login móvil: **idéntico**.
- Precios: diferencias menores de estilo (~0,3 % escritorio / ~0,8 % móvil) tras integrar Nuxt UI, sin overflow ni regresiones de accesibilidad.
- Paneles internos migrados a Nuxt UI: cambios menores de altura/estilo esperados (p. ej. organización 2096→2083 px, perfil 1627→1669 px, comercio 1261→1249 px), sin recortes ni regresiones observadas.
- La captura histórica de homepage en `docs/reviews/mobile/` correspondía a otro estado de datos/seed; contra `main` vivo con los mismos datos la homepage coincide exactamente.

## Validaciones ejecutadas

| Check | Resultado |
|---|---|
| `gofmt -l .` | limpio |
| `go mod verify` | todos los módulos verificados |
| `go vet ./...` | sin observaciones |
| `staticcheck ./...` | sin observaciones |
| `govulncheck ./...` | `No vulnerabilities found.` |
| `go build` | OK |
| `go test -race -p 1 -count=1 ./...` (PostgreSQL descartable) | OK: feature 16.0 s, integration 8.3 s, performance 6.5 s, unit 1.6 s, businesshours 1.0 s |
| `bun install --frozen-lockfile` | OK (458 paquetes, sin cambios) |
| `bun audit` | `No vulnerabilities found (checked 437 packages)` |
| `bun run types:check` | OK |
| `bun run check` / `format:check` | OK (Prettier y `vp check`, 86 archivos) |
| `bun run test:frontend` | 8 passed / 0 failed (30 expectativas) |
| `bun run build` | OK |
| `actionlint` en workflows | limpio |
| Compose production + dev `config --quiet` | OK |
| Migraciones PostgreSQL 18 descartable | 40 migraciones; segunda corrida `No pending migrations found.`; 36 tablas; `avatar_cleanup_tasks` presente |
| Build Docker local no publicado | OK (`nonify-rc2-ci:test`, `linux/amd64`) |
| Playwright E2E Chromium (10 viewports) + WebKit (390) con `CI=1` | 309 passed, 120 skipped, 0 failed |

Nota de entorno local: WebKit requirió librerías del sistema extraídas en `/tmp/opencode` porque el host no tiene `sudo`; no se modificó el repositorio por esto. En CI las dependencias WebKit se instalan normalmente con Playwright.

## Preservación de features 017 y 019

- **017 SEO/GEO**: rutas públicas, canonical/sitemap/robots/llms.txt, metadatos, datos estructurados, página y calculadora de precios, consentimiento, fuentes locales y diseño móvil intactos. Documentos legales siguen con `approved: false`; `T087` sigue bloqueada sin integración MCP; GA4 permanece opt-in (`GA4_ENABLED` por defecto `false`) sin activación.
- **019 Cloudinary**: configuración DEV/STAGING/PROD, resolución por entorno, protección de memoria en producción/staging, migración `avatar_cleanup_tasks`, CSP Report-Only con `res.cloudinary.com`, `AvatarField` y flujos de limpieza/concurrencia se conservan; pruebas usan `AVATARS_DRIVER=memory` y no se escribió en Cloudinary producción.

## Pendientes y bloqueo de release

- Merge final a `main`, despliegue, publicación GHCR y activación de servicios pagos requieren autorización expresa posterior al PR.
- El environment `production` de GitHub debe tener revisores/protección configurados en la configuración del repositorio; el workflow por sí solo no sustituye esa protección.
- La protección de rama/required checks de CI y Security no está configurada a nivel GitHub (API de protección 404 / rulesets vacíos); verificar checks remotos del Draft PR.
- Pendientes pre-lanzamiento de 019: entrega pública sin firma de Cloudinary, retención de metadatos WEBP, migración legacy `clubmas/...` no ejecutada, validación de región/DPA/retención y dry-run/limpieza productiva.
- Los cambios locales de Neon/configuración del workspace raíz se conservaron fuera de esta rama y no se integraron aquí.

## Veredicto

- **GO** para publicar la rama y abrir Draft PR, revisar CI/Security remotos y continuar revisión.
- **NO-GO** para merge final a `main`, publicación GHCR o despliegue productivo hasta verificación remota, autorización expresa y configuración de protecciones operativas.
