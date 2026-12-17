# Resultados de validación rápida

Fecha: 2026-12-17.

| Escenario | Estado | Evidencia |
|---|---|---|
| V1 Legal y compuerta | ✅ parcial | 404 sin aprobación; 200 pendiente de textos aprobados |
| V2 Móvil | ✅ | Playwright 24/24 en 6 viewports |
| V3 Metadatos y canonical | ✅ | `seo_test.go`, `seo_regression_test.go` |
| V4 JSON-LD | ✅ interno | `seo_schema_test.go`; validador externo pendiente |
| V5 Seguridad | ✅ parcial | Cabeceras en app; HSTS en despliegue pendiente |
| V6 Comerciales y FAQ | ✅ | Pruebas con `published_pages` |
| V7 Sitemap/robots/404/noindex | ✅ | `seo_test.go`, `seo_geo_test.go` |
| V8 llms.txt | ✅ | `seo_geo_test.go` |
| V9 Recursos | ✅ parcial | Índice 200; artículos 404 hasta aprobación |
| V10 Rendimiento/caché | ✅ parcial | Tipografías unificadas; Lighthouse pendiente |
| V11 Analítica | ⛔ bloqueado | Sin credenciales |
| V12 Reevaluación | ⛔ pendiente | Fecha 2027-01-15 |
| V13 Accesibilidad | ✅ parcial | axe en `/` y FAQ; resto pendiente |

Comandos ejecutados:

```bash
GOTOOLCHAIN=go1.27.5 go test ./...
GOTOOLCHAIN=go1.27.5 go vet ./...
bun run types:check
bun run check
bun run build
bunx playwright test
```
