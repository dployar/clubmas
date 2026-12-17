# Analítica, indexación y monitoreo

| Proveedor | Identificador | Verificación | Estado | Consentimiento |
|---|---|---|---|---|
| Google Search Console | pendiente | meta o DNS | unavailable | no aplica |
| Bing Webmaster Tools | pendiente | meta o DNS | unavailable | no aplica |
| GA4 | pendiente | `GA4_MEASUREMENT_ID` | unavailable | requerido |

## Reglas

- Sin credenciales no se inventan datos: impresiones, clics, CTR, páginas indexadas, backlinks y
  palabras clave quedan en `null`.
- GA4 solo se carga con identificador configurado y consentimiento de la persona usuaria.
- La solicitud de demo se mide como evento comercial cuando la analítica está habilitada.
- El sitemap se envía a los buscadores autorizados; si no hay acceso, se registra el bloqueo.

## Monitoreo de CWV

- Laboratorio: Lighthouse según `seo-lighthouse.md`.
- Campo: CrUX/PageSpeed Insights cuando existan datos de tráfico.
- Se reportan por separado; un dato de laboratorio no sustituye al de campo.

## Backlinks y palabras clave

Línea de base: `null` (sin fuente disponible). Se completa cuando el propietario habilite una
herramienta autorizada.
