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
