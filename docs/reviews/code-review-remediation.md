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
| S16 | Segunda revisión: CSP documentada desactualizada y `baseURL` con parámetro muerto | `docs/reviews/seo-csp-evaluation.md`, `handlers/public/meta.go` | Media | Resuelto | Política report-only sincronizada con `middleware/security_headers.go`; `baseURL` eliminado y los handlers usan `site.OfficialURL` | ✅ Resuelto |
| S17 | Segunda revisión: T049 sin archivo de prueba dedicado y sin verificar ≥600 palabras/CTA/enlaces | `specs/.../tasks.md`, `tests/feature/seo_commercial_test.go` | Media | Resuelto | Prueba de feature para las tres páginas comerciales: title/description únicos, H1, ≥600 palabras, CTA, enlaces y contenido no duplicado | ✅ Resuelto |
| S18 | Segunda revisión: listas de tokens de IA repetidas entre robots y llms | `handlers/public/seo.go`, `handlers/public/llms.go` | Baja | Resuelto | `handlers/public/ai_policy.go` centraliza agentes de búsqueda y entrenamiento | ✅ Resuelto |
| D1 | Duplicación del formulario admin (`LandingContent` vs `Landing`) | `handlers/admin/site_settings.go`, `Content.vue` | Baja | Diferido | Refactor de contrato Vue+Go fuera del alcance de esta feature; requiere pruebas del panel | ⏳ Diferido |
| D2 | Bloques Nginx repetidos entre `nginx.conf` y plantilla de producción | `docker/nginx*.conf*` | Baja | Diferido | Unificar con `include` exige cambiar montajes de Compose e infraestructura; no se modifica infraestructura | ⏳ Diferido |
| D5 | Versión de Go repetida en tres workflows (`GO_VERSION`) | `.github/workflows/*.yml` | Baja | Diferido | Compartirla requiere variable de repositorio/organización o workflow reutilizable; no se modifican configuraciones de administración del repo | ⏳ Diferido |
| D6 | Cargador genérico `loadIndexed[T]` con cinco callbacks | `services/site/content.go` | Baja | Aceptado | Un solo loader para dos tipos; comparte validación, detección de duplicados y lectura de cuerpo. Simplificarlo más reintroduce duplicación (primer hallazgo) | ✅ Aceptado con justificación |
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


## Segunda revisión independiente (2026-12-17)

Se repitió la revisión de dos ejes sobre los commits hasta `ff5fd50` (antes de las correcciones
S16–S18). Clasificación de los hallazgos originales:

| Eje | Hallazgo | Clasificación |
|---|---|---|
| Estándares | Tipografía local documentada | Resuelto |
| Estándares | Tokens de `landing.css` sin hex | Resuelto |
| Estándares | TypeScript E2E en `types:check` | Resuelto |
| Estándares | `content.go` duplicado | Resuelto; simplificación adicional diferida (D6) |
| Estándares | `pricing.ts` con fallbacks | Resuelto |
| Estándares | `PageMeta.Sitemap` sin uso | Resuelto |
| Estándares | Versiones de consentimiento duplicadas | Resuelto |
| Estándares | `Pricing` helpers de formato | Falso positivo justificado |
| Estándares | Configuración admin duplicada | Diferido (D1) |
| Estándares | Nginx duplicado | Diferido (D2) |
| Estándares | Rutas E2E duplicadas | Resuelto |
| Estándares | Versión Go duplicada | Resuelto en Playwright; workflows diferidos (D5) |
| Estándares | CSP Report-Only documentada | Resuelto tras S16; enforce queda dependiente de staging (D3) |
| Estándares | Documentación CSP desactualizada | Resuelto (S16) |
| Estándares | BaseURL como Middle Man | Resuelto (S16) |
| Especificación | FR-005 teléfono | Resuelto |
| Especificación | FR-026 verify-email | Resuelto |
| Especificación | FR-076 robots/llms IA | Resuelto |
| Especificación | US2 móvil | Resuelto |
| Especificación | Trazabilidad T018/T044/T057/T063/T075 | Resuelto |
| Especificación | Compuerta legal sitemap/llms/footer | Resuelto |
| Especificación | FR-082 RelatedPath | Resuelto |
| Especificación | FR-105 constantes de precios | Resuelto |
| Especificación | FR-015 canonical | Resuelto |
| Especificación | Objetivo LCP | Resuelto (≤2,5 s especificación; ≤1,8 s aspiracional) |
| Especificación | FR-030 schema Organization/SoftwareApplication | Resuelto |
| Especificación | Scope creep | Ninguno; extensiones autorizadas en historial |
| Especificación | T049 sin prueba dedicada | Resuelto (S17) |
| Especificación | Listas de tokens IA duplicadas | Resuelto (S18) |

No quedan hallazgos críticos confirmados sin resolver. Los pendientes son las decisiones diferidas
D1, D2, D3, D5 y D6 y los bloqueos externos (aprobaciones legales/editoriales, GA4 y credenciales).
