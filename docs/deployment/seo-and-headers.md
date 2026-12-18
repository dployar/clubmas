# SEO, cabeceras y caché en despliegue

## Cabeceras de aplicación

| Cabecera | Valor | Nota |
|---|---|---|
| Strict-Transport-Security | `max-age=31536000` | Solo HTTPS; sin `includeSubDomains` |
| Referrer-Policy | `strict-origin-when-cross-origin` | Todas las respuestas |
| Permissions-Policy | `camera=(), microphone=(), geolocation=(), payment=(), usb=()` | Ampliar solo si una función real lo requiere |
| Content-Security-Policy-Report-Only | ver `docs/reviews/seo-csp-evaluation.md` | No aplicada aún en enforce |

## Nginx

- Redirección `http` → `https` con 308 y HSTS en la respuesta de redirección.
- `www.nonify.app` → `nonify.app` con 301 conservando ruta y query tanto en HTTP como en HTTPS
  (incluye assets estáticos y `/cdn-cgi/`); el certificado del origen debe cubrir `app`, apex y `www`.
  Cloudflare también aplica una Single Redirect 301 de respaldo.
- `location ^~ /cdn-cgi/` queda excluido de la redirección HTTP→HTTPS de apex para no romper Cloudflare RUM; en `www` se redirige a `nonify.app` conservando ruta/query.
- `/build/`: `public, max-age=31536000, immutable`.
- `/images/`: `public, max-age=2592000`.
- Usar `proxy_hide_header Cache-Control` antes de `add_header` para evitar valores duplicados.
- Respuestas HTML, autenticadas o con datos personales: sin caché pública.

## Validación en despliegue

```bash
curl -sI https://nonify.app/ | grep -iE 'strict-transport|referrer-policy|permissions-policy'
curl -sI https://nonify.app/build/assets/<archivo> | grep -i cache-control
curl -sI https://www.nonify.app/ | grep -i location
curl -sI https://nonify.app/cdn-cgi/rum | grep -iE 'location|access-control'
```

La validación de configuración (`nginx -t`) y las cabeceras de borde requieren el entorno de
despliegue autorizado; la evidencia local de la integración RC.2/017 con tres hosts está en `docs/deployment/cloudflare-configuration.md`.

## Validación local de Nginx (2026-12-17)

Se validó la sintaxis con `nginx:alpine` en Docker:

- `docker/nginx.production.conf.template` renderizado con `NONIFY_HOST=nonify.app`, certificados autofirmados y `--add-host app:127.0.0.1`: **`nginx -t` exitoso**.
- `docker/nginx.conf` de desarrollo con certificados autofirmados: **`nginx -t` exitoso**.

No se probó el comportamiento en el VPS ni detrás de Cloudflare; eso requiere el entorno autorizado.
