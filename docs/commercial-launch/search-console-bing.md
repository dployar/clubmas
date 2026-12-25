# Search Console, Bing e indexación

**Fecha:** 2026-12-21 · **Estado:** verificación DNS confirmada; envío de
sitemap pendiente de autorización.

## Estado verificado hoy

- Registro TXT de verificación de Google presente en la zona Cloudflare de
  `nonify.app` (`google-site-verification=…`, consultado por API de Cloudflare el
  2026-12-21). No se imprime el valor completo ni se modifica.
- `https://nonify.app/sitemap.xml` responde 200 y contiene **solo**:
  `https://nonify.app/` y `https://nonify.app/preguntas-frecuentes`.
- `https://nonify.app/robots.txt` responde 200 con política de rastreo.
- GA4 permanece desactivado.
- No se usan herramientas de eliminación de URLs ni se envían rutas privadas.

## Google Search Console

Con autorización del propietario y acceso a la cuenta:

1. Crear propiedad de **Dominio** `nonify.app` (recomendado) y verificar por DNS
   TXT. El registro ya existe; no crear uno duplicado.
2. Confirmar que `https://nonify.app/robots.txt` y
   `https://nonify.app/sitemap.xml` responden 200 desde Internet.
3. Enviar `https://nonify.app/sitemap.xml`.
4. Inspeccionar cada URL y **solicitar indexación solo de las aprobadas**:
   - Ahora: `/` y `/preguntas-frecuentes`.
   - Después de la aprobación editorial y legal: `/empresas`, `/comercios`,
     `/colaboradores`, `/recursos` y, con aprobación expresa, `/precios`.
   - Nunca: rutas privadas (`/app`, `/admin`, `/organization`, `/merchant`,
     `/login`, `/up`, etc.), `app.nonify.app` ni documentos legales sin aprobar.
5. Revisar “Páginas” y excluir las noindex/privadas de la lista de errores graves.
6. No enviar `/precios` mientras tenga `noindex, nofollow`.

## Bing Webmaster Tools

1. Verificar `nonify.app` importando desde Google Search Console o por DNS TXT
   (el código admite meta si se define `BING_SITE_VERIFICATION`).
2. Enviar `https://nonify.app/sitemap.xml`.
3. Revisar cobertura, errores de rastreo y Core Web Vitals cuando haya datos.
4. **IndexNow:** evaluar para futuras publicaciones (envío instantáneo de URLs
   nuevas). Requiere clave publicada en el sitio y automatización en la
   publicación. **No se activa ahora**; no hay publicación nueva que anunciar.

## Gating editorial (por qué el sitemap es corto)

| URL | Estado actual | Requisito para indexar |
|---|---|---|
| `/` | 200 | — |
| `/preguntas-frecuentes` | 200 | — |
| `/empresas`, `/comercios`, `/colaboradores` | 404 | `published_pages` incluye `commercial` |
| `/precios` | 200, `noindex` | Aprobación editorial + `published_pages` incluye `pricing` |
| `/recursos` | 404 | `published_pages` incluye `resources` + artículos `approved` |
| `/privacidad`, `/terminos` | 404 | Documentos `approved=true` + `published_pages` |

## Checklist

- [ ] Autorización del propietario para operar Search Console.
- [ ] Propiedad verificada.
- [ ] Sitemap enviado.
- [ ] Indexación solicitada solo para URLs aprobadas.
- [ ] Bing verificado y sitemap enviado.
- [ ] IndexNow evaluado y decidido (no activado por defecto).
- [ ] GA4 sin activar.
