# Gestión comercial de solicitudes de demo

## Comportamiento anterior (auditoría)

| Aspecto | Estado encontrado |
|---|---|
| Endpoints | `POST /demo-request` y `POST /request-demo` |
| Handler | `handlers/public/leads.go` · `LeadsStore` |
| Validación | `kind`, nombre comercial, razón social, RUC, contacto, correo, teléfono, beneficiarios aproximados, tipo de programa y mensaje |
| Almacenamiento | `commercial_leads` en PostgreSQL |
| Estado inicial | `new` |
| Panel | `/admin/leads` con acciones aprobar/rechazar |
| Notificación interna | No existía al recibir la solicitud |
| Confirmación al solicitante | No existía |
| Destinatarios | Ninguno definido en el alta |
| Antispam | CSRF, validación y rate limit de 6 solicitudes por minuto por IP |
| Duplicados | Sin control |
| Consentimiento de marketing | No existía |

## Comportamiento implementado

- La solicitud se guarda en `commercial_leads` **antes** de encolar correos.
- Se agregaron `position` (cargo), `source` (origen) y `marketing_consent` mediante migración versionada.
- Honeypot oculto `company_website`.
- Ventana antiduplicados de 10 minutos por correo normalizado.
- Rate limit existente de 6 solicitudes por minuto por IP.
- Soporte opcional de Cloudflare Turnstile: se activa solo si existen `TURNSTILE_SITE_KEY` y `TURNSTILE_SECRET_KEY`; sin claves no bloquea el formulario. La CSP Report-Only incluye `https://challenges.cloudflare.com` en `script-src`, `frame-src` y `connect-src`.
- Las rutas `/privacidad` y `/terminos` conservan una única fuente de verdad en `resources/content/legal/` y los gates `approved`/`published_pages`; esta integración no agrega vistas legales paralelas ni las incluye en el sitemap sin aprobación.
- El aviso de privacidad junto al formulario enlaza a `/privacidad` solo cuando el documento legal está aprobado y publicado según los gates de 017; mientras esté en borrador se muestra el texto sin enlace y la ruta responde 404. No se publican documentos legales desde esta integración.
- Consentimiento de marketing separado, opcional y no preseleccionado.
- Correos:
  - Notificación interna a `hola@nonify.app`, con Reply-To al solicitante, asunto «Nueva solicitud de demostración — Nonify» y enlace al prospecto en `/admin/leads#lead-<id>`.
  - Confirmación al solicitante, Reply-To `hola@nonify.app`, asunto «Recibimos tu solicitud de demostración de Nonify».
- Si el encolado del correo falla, el prospecto permanece guardado y el error se registra sin datos sensibles.
- El worker existente procesa la cola de base de datos. Un fallo de Resend queda en la cola/fallidos y no elimina el prospecto.

## Panel administrativo

- Ruta: `/admin/leads`.
- Acceso: middleware de superadministrador.
- Estados de seguimiento: nuevo, contactado, calificado, demo agendada, descartado.
- Las acciones aprobar/rechazar siguen creando o descartando la organización/comercio cuando corresponda.
- Cada cambio de estado escribe un registro en `audit_logs` con estado anterior, nuevo y nota.
- Los estados aprobado/convertido/rechazado son terminales para el flujo genérico de seguimiento.

## Resend

Estado verificado el 2026-12-16 mediante la API de Resend con la clave existente de producción:

- Dominio `nonify.app`: **verified**, región `sa-east-1`, envío y recepción habilitados.
- Registros del dominio: DKIM TXT `resend._domainkey` verificado; CNAME SPF `send` y `rsend` verificados; MX de recepción verificado.
- DNS observado en Cloudflare: MX `receive-sae1.forge.rmta.net` prioridad 9, DKIM publicado, DMARC `v=DMARC1; p=none;` y SPF delegado por los CNAME de Resend. No hay TXT SPF en el apex.
- Se envió una prueba interna desde `notificaciones@nonify.app` a `delivered@resend.dev`; Resend la reportó como `delivered`. No se envió a prospectos reales.
- Plan Free: 100 correos por día y 3000 por mes, 3 dominios. Límite de API observado: 10 solicitudes por segundo.
- La API key existente se reutilizó; no se creó ni se expuso una nueva.

Queda por confirmar si `hola@nonify.app` y `beneficios@nonify.app` son buzones, alias o recepción programática. El MX apunta a `receive-sae1.forge.rmta.net` y Resend informa recepción habilitada, pero no expone la lista de direcciones.

## Cloudflare Turnstile

- Widget `Nonify Public Forms` creado en la cuenta Dployar.
- Hostname autorizado: `nonify.app`.
- Modo: Managed, región `world`.
- Site key pública: `0x4AAAAAAGzE_p1ho82PJYKk`.
- La clave privada se guardó solo en archivos de entorno 0600, nunca en Git.
- La validación de un token inválido contra Siteverify devolvió `invalid-input-response`.
- La prueba con un token válido requiere desplegar el formulario en `nonify.app`.

## Pendientes

- Confirmar titularidad y datos legales de Dployar/Nonify.
- Aprobar los borradores de privacidad y términos con asesoría legal.
- Confirmar los buzones `hola@` y `beneficios@`.
- Desplegar el candidato con Turnstile y las notificaciones.
- Definir destino externo de backups.
