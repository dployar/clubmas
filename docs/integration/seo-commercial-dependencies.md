# Dependencias entre SEO/GEO y la feature comercial pública

**Fecha**: 2026-12-17 · **Worktree SEO**: `017-seo-geo-brand-authority` (HEAD `14b9b6d` al momento de la revisión) · **Worktree comercial**: `public-site-commercial` (solo lectura).

Este documento distingue **hechos verificados** de **información reportada**. No reimplementa la feature comercial ni modifica sus archivos, credenciales, DNS, MX o configuraciones externas.

## 1. Hechos verificados en el worktree SEO actual

- Rutas públicas: `/`, `/empresas`, `/comercios`, `/colaboradores`, `/preguntas-frecuentes`, `/privacidad`, `/terminos`, `/recursos`, `/recursos/{slug}`, `/llms.txt`, `/sitemap.xml`, `/robots.txt`, `/merchants/{merchant}`, `/benefits/{benefit}`.
- Plantillas: `resources/views/public/layout.html`, `partials/{header,footer,cta}.html`, `page.html`, `faq.html`, `empresas.html`, `comercios.html`, `colaboradores.html`, `resources/{index,show}.html`.
- Metadatos: `services/site/seo.go` + `04-titles-and-descriptions.csv` (aprobados).
- Documentación legal: `resources/content/legal/` (9 documentos, `approved=false`) y `docs/legal/`.
- Nginx: `docker/nginx.conf` y `docker/nginx.production.conf.template` con redirección `www`, exclusión `/cdn-cgi/` y caché de estáticos.
- CSP: `middleware/security_headers.go`, en modo **report-only**.
- Cloudflare: no hay integración en el código. El informe de despliegue indica DNS en Namecheap y ausencia de proxy de Cloudflare.
- Turnstile: **no implementado** en este worktree.
- Resend: solo `RESEND_API_KEY` en `.env.example`; el informe de despliegue indica que la clave disponible es inválida.
- Formularios: `POST /demo-request` y `POST /request-demo` en `handlers/public/leads.go`.
- Cookies: sesión y CSRF; **no hay mecanismo de consentimiento de analítica** implementado.
- Controles de publicación: `SiteSetting.published_pages` + `approved` del documento.

## 2. Información reportada por la feature comercial

Solo se consigna lo que la otra feature o el propietario reportan. No se verificó extremo a extremo desde este worktree:

- El dominio `nonify.app` está verificado en Resend.
- Se realizó una prueba de envío exitosa.
- Turnstile está integrado en esa rama.
- Existe una configuración de Cloudflare documentada.

## 3. Verificación de solo lectura en `public-site-commercial`

| Aspecto | Hallazgo en la otra rama | Estado |
|---|---|---|
| Turnstile | Campo `cf-turnstile-response` y `verifyTurnstile` con `challenges.cloudflare.com` en `handlers/public/leads.go`; ruta asociada | Verificado en su código (lectura) |
| Cloudflare | `docs/deployment/cloudflare-configuration.md`: zona `nonify.app`, cuenta Dployar, plan Free, estado `pending`; DNS aún en Namecheap; registros A/CNAME/MX/DKIM/DMARC configurados | Verificado en su documento |
| Resend | Solo `RESEND_API_KEY=` en `.env.example` | No se verificó dominio ni envío |
| Páginas legales | `resources/views/public/privacidad.html` y `terminos.html` como vistas | Verificado |
| Nginx | `docker/nginx.conf` con el mismo esquema de caché; sin cabeceras CSP propias | Verificado |
| Parciales públicos | Existe `resources/views/public/partials/` | Verificado |

## 4. Archivos potencialmente compartidos

- `routes/web.go` (rutas públicas y de leads).
- `handlers/public/leads.go` (Turnstile + consentimiento).
- `handlers/public/landing.go` (metadatos y home).
- `resources/views/public/home.html` y `partials/*`.
- `resources/views/public/privacidad.html` / `terminos.html` **frente a** `resources/content/legal/*` (dos modelos distintos para el mismo contenido).
- `bootstrap/app.go` (middleware, head, CSP).
- `docker/nginx.conf` y `docker/nginx.production.conf.template`.
- `.env.example` (Resend, Turnstile, GA4).
- `tests/feature/leads_test.go` y pruebas SEO.
- `package.json` / `bun.lock` (dependencias de pruebas).

## 5. Matriz de integración

| Tema | SEO/GEO actual | Comercial (reportado/verificado) | Acción de integración |
|---|---|---|---|
| Rutas públicas | Extendidas con contenido y recursos | Rutas propias del sitio comercial | Fusionar sin duplicar handlers |
| Plantillas HTML | Layout + parciales | Home/legales propios | Decidir una sola plantilla base |
| Metadatos | Registro central + CSV aprobado | Metadatos propios | Mantener el registro central; no degradar el CSV |
| Documentación legal | 9 documentos embebidos, no publicados | Vistas privacidad/terminos | Una sola fuente de verdad antes de publicar |
| Nginx | www→apex, `/cdn-cgi/`, caché | Configuración de Cloudflare | Reconciliar redirecciones y proxy |
| CSP | Report-only, sin Turnstile | Turnstile requiere `challenges.cloudflare.com` | Ampliar `script-src`, `frame-src` y `connect-src` antes de enforce |
| Cloudflare | Sin proxy actual | Configuración documentada, zona pending | Coordinar el corte de DNS con autorización |
| Turnstile | No implementado | Integrado | No reimplementar; al integrar, añadir su CSP y pruebas |
| Resend | Clave inválida en el entorno local | Dominio verificado y envío exitoso (reportado) | Reutilizar la configuración verificada, sin tocar DNS/MX |
| Formularios | Leads con throttling y aviso de privacidad | Turnstile en el formulario | Añadir consentimiento y verificación antispam sin romper CSRF |
| Cookies | Sesión/CSRF | Puede incluir cookies de Cloudflare | Actualizar la política de cookies con la tabla real |
| Consentimiento | No implementado | No verificado | Implementar antes de GA4 |
| Controles de publicación | `published_pages` + `approved` | Rutas directas | Unificar criterio antes de publicar legales |
| Pruebas de integración | Go/Playwright propios | Pruebas de la otra rama | Ejecutar la suite completa tras el merge |

## 6. Pruebas de integración necesarias (no ejecutadas en esta rama)

1. Envío del formulario de demo con Turnstile válido, inválido y ausente.
2. Consentimiento: sin aceptación no se carga GA4; rechazo y revocación funcionan.
3. Una sola página legal publicada por ruta (sin duplicar vistas y contenido).
4. Metadatos únicos tras fusionar ambos registros.
5. Redirecciones `www`/HTTP/`/cdn-cgi/` con Cloudflare activo.
6. CSP con Turnstile, Bunny Fonts y Vite en modo report-only y luego enforce.
7. Caché de estáticos y ausencia de caché pública en respuestas autenticadas.
8. Suite completa de Go, TypeScript, Playwright y Lighthouse.

## 7. Riesgos de integración

- **Conflicto de modelo legal**: vistas HTML frente a contenido embebido.
- **Doble implementación de Turnstile** o de consentimiento.
- **CSP rota** al añadir Turnstile sin actualizar directivas.
- **Metadatos duplicados** si ambos registros se mantienen.
- **Redirects contradictorios** entre Nginx, Cloudflare y la app.
- **Publicación accidental** de borradores legales al fusionar.
- **Credenciales**: no copiar claves entre worktrees ni al repositorio.

## 8. Regla de trabajo

No se modifica `public-site-commercial` desde esta rama. La integración se planifica cuando el propietario autorice un merge controlado, con resolución de conflictos dentro del worktree de la feature que se integre.

## 9. Ampliación 2026-12-17: precios y consentimiento

Hecho verificado en este worktree:

- **Precios**: fuente única `services/site/pricing.go`; `/precios` y la homepage la consumen; la calculadora recibe los valores por `data-*`. No hay precios duplicados en JavaScript.
- **Facturación**: solo se muestra en la calculadora. No se modificó el backend de facturación ni se implementaron cobros.
- **Formularios**: `handlers/public/leads.go` sigue siendo el punto compartido; en esta rama no hay Turnstile.
- **Navegación y plantillas**: `partials/{header,footer}.html`, `home.html`, `precios.html` y el layout compartido.
- **Legales**: `resources/content/legal/` con 9 documentos embebidos, `approved=false`. La rama comercial usa vistas `privacidad.html`/`terminos.html`.
- **CSP**: report-only; incluye `www.googletagmanager.com` y `www.google-analytics.com` por el consentimiento, pero no `challenges.cloudflare.com` de Turnstile.
- **Consentimiento**: `resources/js/consent.ts` con `localStorage` y GA4 desactivado por defecto. La rama comercial no tiene este gestor.
- **Turnstile**: no integrado en esta rama; sí en la comercial.

Riesgos de integración nuevos:

1. Dos fuentes de precios si la rama comercial tiene sus propios valores: reconciliar contra `services/site/pricing.go`.
2. Dos gestores de consentimiento o ninguno: debe quedar uno solo.
3. Turnstile requiere ampliar la CSP (`script-src`, `frame-src`, `connect-src`) y decidir su base jurídica de cookies.
4. Los formularios pueden romperse al sumar Turnstile y consentimiento a la vez.
5. La página de precios puede enlazar a rutas que la otra rama no publique: verificar enlaces.

Pruebas de integración añadidas a la lista de la sección 6: cálculo de precios idéntico en servidor y cliente, banner de consentimiento único, Turnstile + consentimiento juntos y CSP con ambos.
