# SEO, inventario de URLs y procedimiento Search Console / Bing

**Fecha:** 2026-12-18  
**Alcance:** release con 017 preservada y consolidador comercial/Cloudflare; GA4 permanece desactivado.

## Inventario definitivo de URLs (código actual)

| URL | Disponible ahora (defaults) | Indexable | En `sitemap.xml` | Observación / acción |
|---|---|---|---|---|
| `https://nonify.app/` | Sí | Sí | Sí | Homepage canónica oficial |
| `https://nonify.app/empresas` | No (404) | No | No | Requiere `published_pages` con `commercial` por aprobación editorial; luego indexable |
| `https://nonify.app/comercios` | No (404) | No | No | Igual que `/empresas` |
| `https://nonify.app/colaboradores` | No (404) | No | No | Igual que `/empresas` |
| `https://nonify.app/precios` | Sí (200) | No (`noindex, nofollow`) | No | Excepción editorial; para indexar se requiere aprobar metadatos/contenido en código (`Approved`) y publicar `pricing` |
| `https://nonify.app/preguntas-frecuentes` | Sí | Sí | Sí | Publicada |
| `https://nonify.app/recursos` | No (404) | No | No | Requiere `published_pages` con `resources`; artículos requieren `approved` |
| `https://nonify.app/privacidad` | No (404) | No | No | Borrador legal `approved=false`; no publicar sin aprobación legal expresa |
| `https://nonify.app/terminos` | No (404) | No | No | Borrador legal `approved=false`; no publicar sin aprobación legal expresa |
| `https://nonify.app/contacto` (PR #8) | Sí (200) | No (`noindex, follow`) | No | Página de contacto operativa fuera de sitemap |
| `https://nonify.app/robots.txt` | Sí | — | — | Política de rastreo + referencia a sitemap |
| `https://nonify.app/sitemap.xml` | Sí | — | — | Solo páginas con `Indexable && Sitemap` |
| `https://nonify.app/llms.txt` | Sí | — | — | Resumen para agentes; respeta gates de publicación/legal |

**Reglas:** no agregar a `sitemap.xml` páginas privadas, con `noindex` ni legales no aprobadas. Las rutas privadas (`/app`, `/admin`, `/organization`, `/merchant`, `/login`, `/verify-email`, `/reset-password`, `/enroll/...`, `/up`, `/mcp`) no deben indexarse ni publicarse en el apex; las páginas privadas llevan `noindex, nofollow`. `https://app.nonify.app` es origen de plataforma, no del sitemap público.

## Configuración previa al envío

1. Confirmar consolidación Cloudflare/PR #6: zona activa, certificado de tres hosts, 301 `www → nonify.app`, 308 HTTP→HTTPS, HSTS, regla de rutas públicas actualizada y caché privada bypass en sesiones/API.
2. Confirmar despliegue autorizado con `NONIFY_PUBLIC_URL=https://nonify.app`, `NONIFY_PUBLIC_HOST=nonify.app`, `NONIFY_WWW_HOST=www.nonify.app` y `APP_URL=https://app.nonify.app`.
3. Decidir con el propietario qué páginas comerciales se publican (`published_pages`: `commercial`, `resources`); revisar contenido y metadatos antes de habilitar. Mantener `/precios` en `noindex` hasta aprobación editorial expresa.
4. Mantener documentos legales con `approved=false` y fuera de sitemap hasta aprobación legal. No publicar `/privacidad`/`/terminos` por conveniencia técnica.
5. Verificar en el HTML desplegado: canonical oficial `https://nonify.app`, meta robots correctos, JSON-LD, `hreflang` no aplica (sitio es-PY), sitemap solo con URLs habilitadas, `robots.txt` sin `Disallow` de rutas HTML privadas y `llms.txt` coherente.
6. Verificar que `GA4_ENABLED` no esté activo ni se cargue `googletagmanager` sin consentimiento; este release no requiere GA4.

## Google Search Console (post-despliegue, con autorización)

1. Crear propiedad de **Dominio** `nonify.app` (recomendado) y verificar por DNS TXT en Cloudflare. Si se usa propiedad de prefijo URL, el código admite meta de verificación mediante `GOOGLE_SITE_VERIFICATION` en el entorno; cargar el token sin versionarlo ni exponerlo en logs.
2. Una vez DNS/HTTPS propagados, verificar que `https://nonify.app/robots.txt` y `https://nonify.app/sitemap.xml` respondan 200 desde Internet y que el sitemap solo contenga las URLs indexables de la tabla.
3. Enviar `https://nonify.app/sitemap.xml` en Search Console; inspeccionar cada URL habilitada con “Inspección de URL” y solicitar indexación solo para las aprobadas.
4. Revisar “Páginas” (excluidas/no indexadas) para confirmar que privadas/noindex/legales no aparecen como errores graves, y monitorear Core Web Vitals con datos de campo cuando existan.
5. No enviar `app.nonify.app` ni rutas privadas; no usar la herramienta de eliminación sobre URLs que nunca se publicaron.

## Bing Webmaster Tools (post-despliegue, con autorización)

1. Verificar `nonify.app` por importación desde Google Search Console o por DNS TXT; si se usa meta, el código admite `BING_SITE_VERIFICATION` en el entorno.
2. Enviar `https://nonify.app/sitemap.xml`, revisar cobertura y habilitar IndexNow solo si el propietario lo aprueba (no se activa en este release).
3. Revisar informes de rastreo y errores; no enviar URLs privadas ni borradores legales.

## Evidencia local de gates (CI/local)

- Tests de 017 verifican canonical oficial independiente del host, `noindex` de rutas privadas y precios, sitemap sin legales no aprobadas, sitemap sin `/precios` y `llms.txt` coherente.
- Tests de la integración comercial verifican que `/privacidad` y `/terminos` siguen 404 sin `approved` + `published_pages`, y que `/contacto` es `noindex` y no está en sitemap.
- El smoke de staging local con PG18 confirmó 200 en `/`, `/precios`, `/preguntas-frecuentes`, discovery y ausencia de GA4; `/empresas` y `/recursos` quedan 404 hasta publicar `published_pages`.
