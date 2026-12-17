# Contract: cabeceras HTTP y caché

**Feature**: `017-seo-geo-brand-authority` · **Version**: 1.0 · **Date**: 2026-12-16

## Cabeceras de seguridad

| Cabecera | Valor | Aplica a | Condición |
|---|---|---|---|
| `Strict-Transport-Security` | `max-age=31536000` | Respuestas HTTPS | Sin `includeSubDomains` hasta verificar todos los subdominios |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Todas | No debilita el comportamiento actual |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=(), payment=(), usb=()` | Todas | Ampliar solo si una funcionalidad real lo requiere |
| `Content-Security-Policy-Report-Only` | Política documentada | Fase inicial | Se pasa a enforce solo tras verificar que no rompe la app |
| `X-Frame-Options` | `SAMEORIGIN` | Todas | Middleware nativo |
| `X-Content-Type-Options` | `nosniff` | Todas | Middleware nativo |

### Política CSP inicial (report-only)

```text
default-src 'self';
script-src 'self';
style-src 'self' 'unsafe-inline' https://fonts.bunny.net;
font-src 'self' https://fonts.bunny.net;
img-src 'self' data:;
connect-src 'self';
frame-ancestors 'self';
base-uri 'self';
form-action 'self';
object-src 'none'
```

`'unsafe-inline'` en `style-src` existe por los estilos inline actuales; se elimina cuando la migración
a `app.css` esté completa. La política se evalúa antes de aplicarse (FR-038).

## Caché

| Clase de respuesta | `Cache-Control` | Regla |
|---|---|---|
| `/build/*` (hash de Vite) | `public, max-age=31536000, immutable` | Nunca cambia con el mismo nombre |
| `/images/*` | `public, max-age=2592000` | 30 días |
| HTML público | `no-cache` o `public, max-age=0, must-revalidate` | Se revalida; no compartir si hay sesión |
| HTML autenticado / con datos personales | `private, no-store` | Nunca caché compartida |
| `sitemap.xml`, `robots.txt`, `llms.txt` | `public, max-age=3600` (sitemap puede ser menor) | Contenido público derivado |
| SSE / streaming | `no-cache` | Comportamiento nativo existente |
| Respuestas POST | Sin caché | |

## Reglas de borde (Nginx)

- `proxy_hide_header Cache-Control` antes de `add_header` para no duplicar valores.
- Redirección HTTP→HTTPS con 308 y HSTS.
- `www.nonify.app` → `https://nonify.app` con 308.
- `location ^~ /cdn-cgi/` excluido de redirecciones.
- `/build/` y `/images/` con caché estática; el resto proxy a la app.
- No añadir cabeceras de seguridad duplicadas si la app ya las envía.

## Verificación

```bash
curl -sI https://nonify.app/ | grep -iE 'strict-transport|referrer-policy|permissions-policy|cache-control'
curl -sI https://nonify.app/build/assets/<archivo> | grep -i cache-control
curl -sI https://www.nonify.app/ | grep -iE 'location|strict-transport'
curl -sI https://nonify.app/cdn-cgi/trace | grep -i location
```

En pruebas locales se verifica el middleware de la app; las reglas de Nginx se verifican en el
entorno de despliegue autorizado.
