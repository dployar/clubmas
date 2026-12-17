# Evaluación de Content Security Policy

Estado: **report-only**. No se aplica en modo *enforce* todavía.

## Política actual (Report-Only)

```text
default-src 'self';
script-src 'self' https://www.googletagmanager.com;
style-src 'self' 'unsafe-inline';
font-src 'self';
img-src 'self' data:;
connect-src 'self' https://www.google-analytics.com https://region1.google-analytics.com;
frame-ancestors 'self';
base-uri 'self';
form-action 'self';
object-src 'none'
```

Los dominios de Google solo se permiten en report-only para el Consent Mode preparado; con GA4
desactivado por defecto no se cargan scripts ni se envían solicitudes.

## Por qué no se aplica aún

- `style-src 'unsafe-inline'` es necesario mientras queden estilos inline en la landing y en
  componentes de Inertia.
- Los assets de Vite en desarrollo usan el servidor local y HMR; la política de producción debe
  probarse con `bun run build`.
- Faltan verificar integraciones externas (Cloudflare RUM, analítica cuando se habilite).

## Requisitos para pasar a enforce en staging

1. **CSP Report-Only no protege contra XSS**: solo informa violaciones. No debe presentarse como
   control efectivo hasta aplicar la política en modo enforce.
2. Validar la política integrada con Turnstile (`challenges.cloudflare.com` en `script-src`,
   `frame-src` y `connect-src`), Cloudinary (`res.cloudinary.com` en `img-src`/`connect-src`),
   Bunny Fonts ya no aplica (fuentes locales), y cualquier analítica autorizada.
3. Probar con el build de producción detrás de Nginx y Cloudflare todas las rutas públicas y
   paneles, formularios, QR, descargas y login.
4. No habilitar `upgrade-insecure-requests` ni `includeSubDomains` sin verificar todos los
   subdominios.

## Criterio para pasar a enforce

1. Eliminar los estilos inline pendientes o migrarlos a `app.css`.
2. Probar la política con el build de producción en todas las rutas públicas y privadas.
3. Verificar que no se rompen formularios, QR, descarga de comprobantes, login ni paneles.
4. No habilitar `upgrade-insecure-requests` ni `includeSubDomains` sin verificar todos los
   subdominios.
