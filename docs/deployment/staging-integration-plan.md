# Staging integral — plan aislado y evidencia local

**Fecha:** 2026-12-18  
**Estado:** no aprovisionado en infraestructura real; plan y smoke local ejecutados sin tocar producción ni contratar servicios.

## Objetivo

Validar el candidato integrado en un entorno aislado de producción antes de publicar la imagen definitiva o desplegar.

## Aislamiento requerido (pendiente de autorización/credenciales)

| Recurso | Regla de aislamiento |
|---|---|
| Dominio | `app-staging.nonify.app` (DNS separado o resolución por WireGuard); nunca servir staging en hosts de producción |
| Base de datos | Base/rama propia de staging en proveedor autorizado o PostgreSQL 18 dedicado; nunca `nonify_prod`; migraciones y backup con conexión directa propia |
| Credenciales | Set independiente de staging: `APP_KEY`, base, `CLOUDINARY_*_STAGING`, Resend de prueba, Turnstile de prueba si se valida; no reutilizar secretos productivos |
| Cloudinary | Cuenta/carpeta `nonify/staging` con `AVATARS_DRIVER=cloudinary`; prohibido escribir en `nonify/production` |
| Correo | Resend de prueba o `MAIL_MAILER=log`; no enviar a prospectos/clientes reales |
| GA4 | `GA4_ENABLED` ausente/false y sin `GA4_MEASUREMENT_ID` |
| Datos | Solo seed demo/ficticio; nunca copiar datos productivos reales |
| Red | Proyecto Compose, subnet, rango dinámico, IP proxy, volúmenes y nombre de proyecto propios; staging apagado cuando no se use |
| Presupuesto | No contratar infraestructura adicional sin autorización; usar recursos existentes o locales descartables |

## Configuración de referencia (sin valores secretos)

```dotenv
APP_NAME=Nonify
APP_ENV=staging
APP_DEBUG=false
APP_URL=https://app-staging.nonify.app
APP_TIMEZONE=America/Asuncion
SESSION_DRIVER=database
SESSION_SECURE_COOKIE=true
CACHE_STORE=database
QUEUE_CONNECTION=database
MAIL_MAILER=log
MAIL_FROM_ADDRESS=notificaciones@nonify.app
AVATARS_DRIVER=cloudinary
CLOUDINARY_ROOT_FOLDER=nonify/staging
CLOUDINARY_FOLDER_MODE=dynamic
# GA4_ENABLED no definir (desactivado)
# TURNSTILE_* solo claves de prueba/staging si se habilita el widget
```

Para Compose de staging: `NONIFY_HOST=app-staging.nonify.app`, `NONIFY_PUBLIC_URL`/hosts públicos vacíos salvo que se configure un apex staging aislado, `NONIFY_PG_CLIENT_IMAGE=postgres:18-alpine`, `NONIFY_TLS_DIR`/`NONIFY_REAL_IP_CONF` propios y `DATABASE_URL`/`DATABASE_DIRECT_URL` del entorno staging (nunca las de producción).

## Validación ejecutada en entorno local descartable

Se ejecutó un smoke de staging local con PostgreSQL 18 descartable (`nonify_staging`), `APP_ENV=staging`, `AVATARS_DRIVER=memory` solo para el smoke sin credenciales externas, `MAIL_MAILER=log`, seed demo ficticio y GA4 sin configurar:

- `migrate --force` idempotente (41 migraciones, segunda corrida sin pendientes).
- `db:seed --force demo` sobre base descartable.
- `/up`, `/`, `/precios`, `/preguntas-frecuentes`, `/login`, `/robots.txt`, `/sitemap.xml`, `/llms.txt`: HTTP 200.
- `/empresas` y `/recursos`: HTTP 404 por gates de `published_policies`/`published_pages` de 017 (no error).
- HTML público sin `googletagmanager` (GA4 desactivado).
- Suite automatizada del candidato: Go feature/integration/performance/unit, frontend tests, Playwright Chromium+WebKit (CI), axe/overflow/precios/consentimiento, migraciones idempotentes PG18 y build Docker local no publicado.

## Checklist integral a completar en staging real

- [ ] Registro, autenticación, recuperación de contraseña, invitaciones y verificación de correo con proveedor de prueba.
- [ ] Organizaciones, colaboradores, comercios, beneficios, cupones, QR, canje y rechazo de doble canje.
- [ ] Avatares: carga/reemplazo/baja, entrega privada autorizada (usuario/organización), logotipo público de comercio, legados y reintentos de limpieza con `CLOUDINARY_*_STAGING` (nunca producción).
- [ ] Suscripciones, facturación, reportes y exportaciones con datos ficticios.
- [ ] Formulario comercial, honeypot, deduplicación, consentimiento, Turnstile de prueba (si se configura), notificaciones/confirmaciones y fallo de correo sin pérdida de lead.
- [ ] Worker y scheduler ejecutando cola/agenda; revisar reintentos y logs sin secretos.
- [ ] Migraciones aplicadas dos veces, backup directo de staging y restauración en base `restore_*` de staging.
- [ ] Seguridad: headers/CSP, HSTS HTTPS, cookies Secure, bloqueo de rutas privadas, aislamiento de tenants y permisos.
- [ ] Rendimiento: latencia DB, uso de memoria/CPU, health checks y comportamiento bajo carga representativa.
- [ ] Accesibilidad móvil: axe WCAG 2.2 AA, navegación por teclado, viewports 320–430 y WebKit.
- [ ] Apagar staging al terminar si compite con producción.

No ejecutar migraciones productivas, no modificar DNS/credenciales productivas y no contratar servicios adicionales sin autorización.
