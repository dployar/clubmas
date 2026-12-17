# Remediación de revisión de código (dos ejes)

**Fecha**: 2026-12-17 · **Rama**: `017-seo-geo-brand-authority`
**Alcance**: hallazgos confirmados de la revisión de estándares y especificación sobre `main..HEAD`.

## Matriz de remediación

| ID | Hallazgo | Evidencia | Prioridad | Decisión | Solución y pruebas | Estado |
|---|---|---|---|---|---|---|
| S1 | Compuertas de publicación inconsistentes: llms/footer enlazaban legales sin aprobar; sitemap no consideraba aprobación de archivo | `handlers/public/llms.go`, `partials/footer.html`, `services/site/seo.go` | Crítica | Resuelto | `services/site/publishing.go` con `ResolvePages`/`EffectivePages`/`PageStatus`/`SitemapPages`/`LinkablePages`; footer/header/home usan `IsLinkable`; tests unitarios de combinaciones y `seo_publication_gates_test.go` | ✅ Resuelto |
| S2 | Canonical dependiente del Host y cabeceras forwarded | `bootstrap/app.go`, `handlers/public/meta.go` | Crítica | Resuelto | `Canonical` fijo en `https://nonify.app` + ruta para páginas públicas y fichas; `baseURL` usa dominio oficial; prueba con `Host`/`X-Forwarded-Host` maliciosos | ✅ Resuelto |
| S3 | `/verify-email` sin `noindex` | `routes/web.go` | Alta | Resuelto | `WithHead(noindex, nofollow)` en el grupo autenticado; prueba con usuario sin verificar | ✅ Resuelto |
| S4 | Constantes comerciales duplicadas en `pricing.ts`, homepage y plantillas | `resources/js/pricing.ts`, `home.html`, `empresas.html` | Crítica | Resuelto | Eliminados fallbacks numéricos; si faltan datos se deshabilita la calculadora y muestra mensaje; plantillas usan `.Pricing`; servidor renderiza valores iniciales | ✅ Resuelto |
| S5 | `Calculate` de Go sin uso real y sin paridad con TypeScript | `services/site/pricing.go`, `pricing.ts` | Alta | Resuelto | Go renderiza totales iniciales; fixture `tests/fixtures/pricing-vectors.json` generado desde Go y consumido por Playwright (9 casos mensual/anual); prueba Go falla si el fixture se desactualiza | ✅ Resuelto |
| S6 | Design system desactualizado (Bunny Fonts) y tokens duplicados en `landing.css` | `docs/design-system.md`, `resources/css/landing.css` | Alta | Resuelto | Documentación de fuentes locales OFL, preload, fallbacks y CSP; `landing.css` referencia `var(--color-*)` sin hex; prueba E2E de copy y fuentes | ✅ Resuelto |
| S7 | TypeScript de configuración/E2E fuera de `types:check` | `tsconfig.json` | Media | Resuelto | `include` ampliado a `playwright.config.ts` y `tests/e2e/**/*.ts`; comprobado con `bun run types:check` y `vp check` | ✅ Resuelto |
| S8 | FR-005: teléfono de contacto no renderizado | `resources/views/public/page.html`, `partials/footer.html`, `home.html` | Media | Resuelto | Teléfono configurado renderizado en footer y páginas legales; prueba de feature | ✅ Resuelto |
| S9 | FR-082: `RelatedPath` del artículo no renderizado | `resources/views/public/resources/show.html` | Media | Resuelto | Enlace renderizado solo si la ruta relacionada es enlazable (`IsLinkable`) | ✅ Resuelto |
| S10 | FR-030: Organization sin descripción; SoftwareApplication sin logotipo; schema inline duplicado | `services/site/schema.go`, `handlers/public/content.go` | Media | Resuelto | Organization con descripción; SoftwareApplication con logo; `PricingSoftwareApplicationSchema` compartido; pruebas unitarias y de feature | ✅ Resuelto |
| S11 | FR-076: robots permitía GPTBot y no diferenciaba búsqueda/recuperación/entrenamiento | `handlers/public/seo.go`, `llms.go` | Alta | Resuelto | Política con grupos allow/deny, sección en llms.txt y documento `docs/reviews/ai-crawler-policy.md` con fuentes oficiales; pruebas | ✅ Resuelto |
| S12 | FR-026/US2: cobertura móvil insuficiente; menú oculto en móvil | `tests/e2e/mobile-overflow.spec.ts`, `resources/css/landing.css` | Media | Resuelto | Menú visible con wrap en móvil; pruebas de hero, tarjetas, navegación, CTA, FAQ, calculadora, formulario y recortes | ✅ Resuelto |
| S13 | Trazabilidad T018/T044/T057/T063/T075 a archivos inexistentes | `specs/017-seo-geo-brand-authority/tasks.md` | Media | Resuelto | Referencias actualizadas a los archivos reales; historial de ampliaciones en spec/plan/tasks | ✅ Resuelto |
| S14 | Omisiones de pruebas no revisadas | `docs/development/ci.md` | Baja | Resuelto | Motivos por spec y viewport documentados; ninguna prueba eliminada | ✅ Resuelto |
| S15 | Smells: cargador duplicado en `content.go`; `PageMeta.Sitemap` sin uso; versiones de consentimiento duplicadas; métodos triviales de `Pricing`; listas de rutas E2E; versión de Go duplicada | varios | Baja | Resuelto | Cargador genérico `loadIndexed`; `Sitemap` usado en `SitemapPages`; atributos de versión duplicados retirados; campos en `Pricing`; `tests/e2e/public-paths.ts`; `GOTOOLCHAIN=auto` en Playwright | ✅ Resuelto |
| D1 | Duplicación del formulario admin (`LandingContent` vs `Landing`) | `handlers/admin/site_settings.go`, `Content.vue` | Baja | Diferido | Refactor de contrato Vue+Go fuera del alcance de esta feature; requiere pruebas del panel | ⏳ Diferido |
| D2 | Bloques Nginx repetidos entre `nginx.conf` y plantilla de producción | `docker/nginx*.conf*` | Baja | Diferido | Unificar con `include` exige cambiar montajes de Compose e infraestructura; no se modifica infraestructura | ⏳ Diferido |
| D3 | CSP Report-Only no bloquea XSS | `middleware/security_headers.go` | Observación | Documentado | Se mantiene Report-Only hasta staging; requisitos de enforce documentados | ⏳ Dependiente de staging |
| D4 | `robots.txt` no es control de seguridad | — | Observación | Documentado | Se declara expresamente en robots/llms/política; no sustituye autenticación | ✅ Documentado |
| E1 | `/privacidad`, `/terminos`, artículos y `pricing` aprobados requieren decisión editorial/legal; GA4 requiere credenciales | `docs/legal/`, `docs/reviews/seo-analytics.md` | — | Bloqueado externo | Sin cambios: `approved=false`, T087 bloqueada | ⛔ Externo |

## Cambios descartados

- No se tocaron condiciones comerciales, precios ni el motor de facturación.
- No se modificó la política de GA4 ni se activó analítica.
- No se publicaron documentos legales.
- No se cambió la identidad visual ni la estructura de rutas.

## Verificación

- `gofmt`, `go vet ./...`, `go test ./...`: ejecutados en el worktree.
- `bun run types:check`, `bun run check`, `bun run build`, Playwright y axe.
- `actionlint` sobre los workflows.
- Resultados de CI en `docs/development/ci.md` y en el Pull Request.
