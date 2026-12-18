# Integración continua

**Fecha**: 2026-12-17 · **Repositorio**: `dployar/clubmas` (público) · **Rama**: `017-seo-geo-brand-authority`

## 1. Workflows

| Archivo | Disparadores | Propósito |
|---|---|---|
| `.github/workflows/ci.yml` | push a cualquier rama, PR a `main`, `workflow_dispatch` | Backend, frontend y E2E |
| `.github/workflows/security.yml` | push, PR a `main`, manual, lunes 06:00 UTC | Vulnerabilidades Go/JS y secretos |
| `.github/workflows/lighthouse.yml` | `workflow_dispatch` | Informe de rendimiento, accesibilidad y SEO |

Todos usan `permissions: contents: read`, `concurrency` con cancelación de ejecuciones obsoletas
y `timeout-minutes` por job. No se usa `pull_request_target`.

## 2. Diagrama de jobs

```text
ci.yml
├── backend ────────────── PostgreSQL 18 · gofmt · go mod verify · go vet · staticcheck · go test -race -p 1
├── frontend ───────────── Bun · bun install --frozen-lockfile · types:check · check · test:frontend · build
├── validation ─────────── PostgreSQL 18 · Compose config · migraciones idempotentes · build Docker local
└── e2e ────────────────── PostgreSQL 18 · AVATARS_DRIVER=memory · build · migrate · seed demo
                          Chromium + WebKit · Playwright · artifact: test-results/ (7 días)

security.yml
├── go-vulnerabilities ─── go mod verify · govulncheck
├── javascript-dependencies ─ bun audit
└── secret-scan ────────── patrones sobre archivos versionados

lighthouse.yml (manual)
└── lighthouse ─────────── PostgreSQL 18 · build · migrate · servidor local
                            home móvil/escritorio · FAQ móvil · precios móvil
                            └── artifact: lighthouse/ (7 días)
```

Los cuatro jobs de `ci.yml` son independientes y corren en paralelo. Los de `security.yml` también.

## 3. Versiones de herramientas

| Herramienta | Versión | Origen |
|---|---|---|
| Go | `1.27.5` | `go.mod` |
| Bun | `1.4.0` | `packageManager` |
| PostgreSQL (CI y desarrollo local) | 18 | `compose.yaml` / `docker/compose.yml` / workflows |
| Playwright | 1.66 | `package.json` / `bun.lock` |
| Lighthouse | 13.5.0 | Instalación fijada en `lighthouse.yml` |
| govulncheck | v1.11.0 | Instalación fijada |
| Acciones | SHA de commit | `checkout`, `setup-go`, `setup-bun`, `upload-artifact` |

> **Nota de volúmenes locales**: en PostgreSQL 18 la imagen oficial monta `PGDATA` dentro de
> `/var/lib/postgresql` (no `/var/lib/postgresql/data`). El Compose local ya usa el punto de montaje
> nuevo. Si existe un volumen `clubmas_pgdata` de PostgreSQL 16 con datos que se quieran conservar,
> respaldarlo/restaurarlo antes de iniciar PostgreSQL 18; no borrar el volumen automáticamente.

## 4. Variables y secretos

No se requieren secretos de repositorio.

| Variable | Uso |
|---|---|
| `GO_VERSION`, `BUN_VERSION` | Versiones fijadas en cada workflow |
| `DATABASE_URL` | Base desechable del service container |
| `APP_KEY` | Se genera por ejecución con `openssl rand -base64 32` y se escribe en `GITHUB_ENV`; no se versiona |
| `APP_ENV=testing` | Entorno de prueba |
| `GA4_MEASUREMENT_ID=G-TEST123456`, `GA4_ENABLED=true` | Solo en E2E, con solicitudes interceptadas; no hay envío real a Google |

No se usan credenciales de producción, Cloudinary, Neon, DigitalOcean, Cloudflare ni Resend.

## 5. Caché

- `actions/setup-go` con `cache: true` cachea módulos y build de Go.
- `actions/setup-bun` cachea el store de Bun según `bun.lock`.
- `concurrency` cancela ejecuciones obsoletas de la misma rama o PR.
- `retention-days: 7` para los artifacts.
- No se versionan `node_modules` ni `public/build`.

## 6. Estrategia de pruebas

- **Backend**: `gofmt`, `go mod verify`, `go vet`, `staticcheck` y `go test -race -p 1 -count=1 ./...`
  sobre PostgreSQL 18 desechable. Cubre autenticación, autorización, tenancy, beneficios, cupones,
  canjes, facturación, leads, SEO/GEO y regresiones.
- **Frontend**: `bun install --frozen-lockfile`, `types:check`, `check` (Prettier + lint + tipos),
  `test:frontend` (pruebas unitarias de utilidades y horarios con `bun test`) y `build`.
- **Validación**: `docker compose -f compose.production.yml config --quiet`, doble ejecución de
  `go run . migrate --force` sobre PostgreSQL 18 desechable y `docker build` local de la imagen de
  producción sin publicación en registro.
- **E2E**: Chromium en 10 viewports y WebKit en 390 px (solo CI), con `AVATARS_DRIVER=memory` y
  datos ficticios del seed demo. Incluye responsive, axe WCAG 2.2 AA, formularios, calculadora de
  precios, navegación, consentimiento, caché, 3G, SEO y CRUD de avatar.
- **Migraciones**: `go run . migrate --force` dos veces sobre base PostgreSQL 18 desechable para
  verificar aplicación e idempotencia.
- **Seguridad**: `govulncheck`, `bun audit` y escaneo básico de secretos.
- **Rendimiento**: Lighthouse manual, 3 ejecuciones por ruta, mediana.

## 7. Pruebas omitidas

Las omisiones de la suite E2E son combinaciones no aplicables por proyecto, no cobertura faltante
de una funcionalidad. En la ejecución RC.2 con 10 proyectos Chromium + 1 WebKit fueron 120
entradas omitidas sobre 12 tests:

| Test(s) | Omitidas | Motivo |
|---|---:|---|
| `avatar-ui-live.spec.ts` CRUD contra Cloudinary Dev | 11 | Requiere `AVATAR_LIVE=1`; no usa Cloudinary Prod ni corre en CI |
| `avatar-ui.spec.ts` capturas | 11 | Requiere `AVATAR_CAPTURE=1`, solo bajo demanda local |
| `captures.spec.ts` capturas móviles (3 tests) | 33 | Capturas solo en `mobile-390` |
| `consent.spec.ts` capturas | 11 | Capturas solo en `mobile-390` |
| `network-and-cache.spec.ts` 3G, caché y táctil (4 tests) | 44 | Medición/auditoría móvil solo en `mobile-390` |
| `pricing.spec.ts` capturas | 9 | Capturas solo en `mobile-390` y `desktop-1440` |
| `avatar-ui.spec.ts` CRUD de avatar con teclado | 10 | Flujo de escritura selectivo; en CI se cubre en `mobile-390` y WebKit |

En CI se añade WebKit 390 px únicamente para validar navegador; las pruebas específicas de CDP y las
capturas/live se omiten allí por diseño.

## 8. Estimación de minutos y costos

| Job | Estimación |
|---|---|
| Backend | 6–10 min |
| Frontend | 3–5 min |
| E2E | 10–15 min |
| **Total por push** | **20–30 min** |
| Security | 3–5 min |
| Lighthouse (manual) | 5–8 min |

El repositorio es **público**: los minutos de runners estándar de GitHub Actions son gratuitos
(USD 0). No se contratan runners pagos ni se amplía ningún plan. La concurrencia y los timeouts
limitan el consumo.

## 9. Ejecución real

- **CI**: https://github.com/dployar/clubmas/actions/runs/50124607458 · commit `897893d` · **success**
  - Backend (Go + PostgreSQL): ✅
  - Frontend (Bun + Vite): ✅
  - E2E (Chromium + WebKit): ✅
- **Security**: https://github.com/dployar/clubmas/actions/runs/50124607517 · commit `897893d` · **success**
  - Go vulnerabilities: ✅
  - JavaScript dependencies: ✅
  - Secret scan: ✅
- **Ejecución previa relevante** (`ff5fd50`): CI y Security exitosos; se corrigieron luego hallazgos de la segunda revisión de código (S16–S18).
- **Primera ejecución** (`d1a8749`): falló formato Go y el secret scan; corregido en `a2aeb0c`.
- **HEAD verificado en CI/Security**: `897893d8b7f95a0433160353f2160de1bd7776d1`.

## 10. Dictamen

**CI: GO.** Existe una ejecución real exitosa en GitHub Actions para backend, frontend, E2E con Chromium y WebKit, y seguridad. El workflow de Lighthouse es manual y no fue ejecutado en esta validación; su sintaxis está validada con `actionlint v1.7.12` y queda pendiente de una ejecución manual cuando se requiera el informe de rendimiento.
