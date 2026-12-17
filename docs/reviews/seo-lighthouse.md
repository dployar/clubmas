# Medición de rendimiento (Lighthouse)

Estado: **pendiente**. No se ejecutó Lighthouse en este entorno.

## Procedimiento acordado

1. Build de producción (`bun run build`) y servidor con `APP_ENV=production` o equivalente.
2. Lighthouse con la misma versión, emulación móvil y throttling en las dos mediciones.
3. Tres ejecuciones por página; se reporta la mediana.
4. URLs: `/`, `/preguntas-frecuentes` y cada página publicada.
5. Guardar LCP, INP y CLS de laboratorio por separado de los datos de campo (CrUX).

## Objetivos

| Métrica | Objetivo |
|---|---|
| LCP | ≤ 2,5 s |
| INP | ≤ 200 ms |
| CLS | ≤ 0,1 |

No se declaran resultados sin medirlos.

## Resultados ejecutados (2026-12-17)

Condiciones: servidor local Go (`SERVER_HOST=0.0.0.0`, `APP_URL=http://host.docker.internal:8000`), contenedor `femtopixel/google-lighthouse` con Lighthouse 13.5.0 y Chromium headless; emulación móvil por defecto y `--preset=desktop` en escritorio. No había Nginx ni Cloudflare delante. Los informes JSON se guardan en `docs/reviews/lighthouse/`.

| URL | Modo | Rendimiento | Accesibilidad | Buenas prácticas | SEO | LCP | CLS | TBT |
|---|---|---|---|---|---|---|---|---|
| `/` | Móvil | 93 | 100 | 78 | 100 | 2.615 ms | 0 | 0 ms |
| `/` | Escritorio | 98 | 100 | 78 | 100 | 860 ms | 0 | 0 ms |
| `/preguntas-frecuentes` | Móvil | 96 | 100 | 78 | 100 | 2.296 ms | 0 | 0 ms |

- **TBT no es INP**: no se reporta como medición de INP. No hay datos de campo (CrUX) disponibles.
- “Buenas prácticas” 78 se debe a que el servidor local usa HTTP sin redirección a HTTPS (`is-on-https`, `redirects-http`), esperado fuera del despliegue TLS.
- No se compara con la auditoría inicial: la línea de base no tenía métricas de rendimiento comparables.
- Objetivo de la especificación: LCP ≤ 2,5 s. Objetivo aspiracional posterior: ≤ 1,8 s. El LCP móvil del homepage (2,104 s en la re-medición) cumple el objetivo de la especificación pero no el aspiracional.

## Re-medición post optimización móvil (2026-12-17)

Mediana de 3 ejecuciones, Lighthouse 13.5.0, contenedor, Chromium headless, servidor Go local sin Nginx/Cloudflare. Móvil simulado; escritorio con `--preset=desktop`.

| Ruta | Modo | Performance | SEO | A11y | LCP | CLS | TBT |
|---|---|---|---|---|---|---|---|
| `/` | Móvil | 99 | 100 | 100 | 2.104 ms | 0 | 0 ms |
| `/` | Escritorio | 100 | 92* | 100 | 527 ms | 0 | 0 ms |
| `/precios` | Móvil | 99 | 66** | 100 | 1.804 ms | 0 | 0 ms |

\* Medición previa al cambio de texto del enlace; la móvil posterior dio 100.
\** `noindex` editorial intencional de `/precios`.

- Tipografías locales: 0 solicitudes de terceros.
- Peso del homepage móvil: 171 KB; 11 solicitudes.
- LCP objetivo ≤ 1,8 s: no alcanzado en `/` (2,1 s), en el límite en `/precios` (1,804 s).
- TBT no es INP; no hay datos de campo.
- Detalle completo en `docs/reviews/mobile-optimization-report.md`.
