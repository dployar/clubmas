# Revisión de seguridad de la superficie pública

Alcance: cambios de la feature 017.

## Controles preservados

- Autenticación y autorización: sin cambios; la suite completa de auth y tenancy pasa.
- CSRF: formularios siguen usando `csrfField`; sin tokens en URL ni logs.
- Sesiones y cookies: atributos existentes intactos.
- Aislamiento multiempresa: sin cambios en consultas de organización.
- Rate limiting del formulario comercial: intacto (`commercial-leads`).

## Controles añadidos

- HSTS `max-age=31536000` solo en HTTPS y sin `includeSubDomains`.
- Referrer-Policy, Permissions-Policy y CSP report-only.
- `noindex, nofollow` en auth, enrollment y paneles; `noindex` en errores.
- `published_pages` como compuerta: no publica contenido no aprobado.
- `sameAs` solo con perfiles verificados.

## Revisión de datos

- Sin datos personales en JSON-LD, sitemap, `llms.txt` ni QR.
- `llms.txt` solo incluye información factual y enlaces públicos.
- Contenido no aprobado responde 404.

## Riesgos residuales

- La CSP no está aplicada en modo enforce.
- Las cabeceras de borde (Nginx/Cloudflare) requieren verificación en despliegue.
- Los textos legales son borradores y no están publicados.
