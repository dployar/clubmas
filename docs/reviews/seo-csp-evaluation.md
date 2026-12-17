# Evaluación de Content Security Policy

Estado: **report-only**. No se aplica en modo *enforce* todavía.

## Política actual (Report-Only)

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

## Por qué no se aplica aún

- `style-src 'unsafe-inline'` es necesario mientras queden estilos inline en la landing y en
  componentes de Inertia.
- Los assets de Vite en desarrollo usan el servidor local y HMR; la política de producción debe
  probarse con `bun run build`.
- Faltan verificar integraciones externas (Cloudflare RUM, analítica cuando se habilite).

## Criterio para pasar a enforce

1. Eliminar los estilos inline pendientes o migrarlos a `app.css`.
2. Probar la política con el build de producción en todas las rutas públicas y privadas.
3. Verificar que no se rompen formularios, QR, descarga de comprobantes, login ni paneles.
4. No habilitar `upgrade-insecure-requests` ni `includeSubDomains` sin verificar todos los
   subdominios.
