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
- LCP móvil del homepage (2,615 s) queda levemente por encima del objetivo de 2,5 s; requiere optimización adicional.
