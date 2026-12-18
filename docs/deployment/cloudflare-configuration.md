# Cloudflare y producción de Nonify

**Fecha de verificación** · 16 de diciembre de 2026

**Zona** · `nonify.app`, cuenta Dployar, plan Free Website, estado `pending`

**Costo adicional** · USD 0. La tarifa del Droplet existente queda fuera de esta operación.

## Delegación y DNS

Cloudflare asignó `riya.ns.cloudflare.com` y `tom.ns.cloudflare.com`. El DNS público todavía delega en `dns1.registrar-servers.com` y `dns2.registrar-servers.com` de Namecheap. La delegación queda pendiente hasta que la landing y los certificados estén preparados en el origen y pueda hacerse el corte sin afectar a la plataforma.

DigitalOcean confirmó por MCP que `nonify-01` está activo en `137.184.48.244`. Cloudflare confirmó estos registros en su zona pendiente:

| Nombre | Tipo | Destino o dato | Proxy | TTL |
| --- | --- | --- | --- | --- |
| `@` | A | `137.184.48.244` | Sí | Auto |
| `www` | CNAME | `nonify.app` | Sí | Auto |
| `app` | A | `137.184.48.244` | Sí | Auto |
| `@` | MX | `9 receive-sae1.forge.rmta.net` | DNS only | 1799 s |
| `send` | CNAME | `send.forge.rmta.net` | DNS only | 1799 s |
| `rsend` | CNAME | `rsend-sae1.forge.rmta.net` | DNS only | 1799 s |
| `resend._domainkey` | TXT | Clave pública DKIM copiada de Namecheap | DNS only | 1799 s |
| `_dmarc` | TXT | `v=DMARC1; p=none;` | DNS only | 1799 s |

El inventario MCP de Namecheap devolvió los ocho registros de la zona previa y el total coincidió con los registros devueltos. Se guardó en `/tmp/nonify-namecheap-before-20261216.json` (modo 0600), junto con las observaciones públicas en `/tmp/nonify-public-dns-20261216.json`. El respaldo previo incluye los A del apex en Vercel (`64.29.17.1` y `216.198.79.1`), el A de `app` en el Droplet y los cinco registros de correo de la tabla. Conservar el inventario en el almacenamiento operativo privado antes del corte. El DNS público no mostró DS, ni registros para `www`, `app-staging` o `mcp`.

## TLS y redirección

- Universal SSL habilitado. El inventario de paquetes de certificados de borde está vacío mientras la zona está pendiente. Always Use HTTPS está habilitado, el mínimo es TLS 1.2 y TLS 1.3, HTTP/2 y HTTP/3 figuran habilitados.
- El modo de origen sigue en Full. La conexión directa al Droplet con SNI `app.nonify.app` validó el certificado y devolvió 200. El mismo origen rechazó TLS con SNI `nonify.app` y `www.nonify.app`. Full (strict) depende de validar los tres nombres en el origen. HSTS de Cloudflare permanece deshabilitado con preload e includeSubDomains desactivados. [Requisitos de Full (strict)](https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/full-strict/)
- Hay una Single Redirect 301 de todo `www.nonify.app` hacia `https://nonify.app` con la ruta y los parámetros de consulta. La regla está habilitada en Cloudflare y su ejecución pública queda pendiente de activación.

## Seguridad y caché

- Cloudflare ofrece mitigación DDoS administrada. Se habilitó el Managed Free Ruleset, un bloqueo para `/mcp` y `/mcp/*` en el apex y la aplicación, y un límite por IP de 10 solicitudes en 10 segundos para POST de login, recuperación, restablecimiento y reenvío de verificación en la aplicación. El límite bloquea durante 10 segundos. Bot Fight Mode sigue deshabilitado para evitar desafíos generales sobre formularios e integraciones.
- Dos Cache Rules hacen elegibles los GET y HEAD de `/build/assets/`, `/icons/`, los favicons y el manifiesto. Los TTL de borde y navegador respetan el origen. Las demás respuestas y las solicitudes con `Authorization` o `X-Inertia` usan bypass, incluidos login, registro, recuperación, sesiones, paneles, datos de organizaciones y beneficiarios, cupones, canjes y APIs. Brotli está habilitado y Rocket Loader está deshabilitado.
- Por SSH se comprobó que Nginx confía en rangos de Cloudflare para `CF-Connecting-IP` y Laravel solo confía en la IP interna de Nginx (`172.30.19.2`). La aplicación, el worker, el scheduler y PostgreSQL carecen de puertos publicados. UFW todavía permite web desde Internet y el origen responde directamente. Restringir 80/443 al borde después de validar tráfico proxy, los rangos vigentes y la vía de recuperación por WireGuard. El host SSH administrativo y el acceso a WireGuard quedan fuera del proxy web. [Rangos IP de Cloudflare](https://www.cloudflare.com/ips/)

## Correo

El MX público coincide con la recepción de Forge. El CNAME de `send.nonify.app` resuelve al destino de Forge, cuyo TXT publica SPF y cuyo MX apunta a feedback. También se comprobó la publicación del DKIM y DMARC. El apex carece de TXT SPF en la consulta pública. Se preservó el CNAME de `send` con su configuración existente, sin agregar un SPF duplicado ni habilitar Email Routing.

La consulta de los dos enlaces de Resend disponibles no encontró el dominio `nonify.app`. Quedan por verificar la cuenta de Forge/Resend que gestiona el dominio, los buzones y el envío y la recepción reales. El contenedor activo usa todavía `no-reply@clubmas.test`. El Compose prepara `notificaciones@nonify.app` como remitente y los mensajes de la aplicación incluyen `beneficios@nonify.app` como Reply-To. La dirección comercial de la landing es `hola@nonify.app` por defecto.

## Configuración preparada en el proyecto

- `compose.production.yml` mantiene `APP_URL=https://app.nonify.app` al usar `NONIFY_HOST=app.nonify.app`. Para habilitar la landing, definir `NONIFY_PUBLIC_URL=https://nonify.app`, `NONIFY_PUBLIC_HOST=nonify.app` y `NONIFY_WWW_HOST=www.nonify.app` en el entorno de Compose. Los tres ajustes se consumen durante el arranque.
- `docker/nginx.production.conf.template` recibe los hosts adicionales, redirige WWW con 301 conservando ruta y query y limita el apex a las rutas públicas de la landing, el formulario, el catálogo, el SEO y los archivos estáticos. Los hosts desconocidos siguen sujetos al servidor por defecto. El certificado configurado en Nginx deberá cubrir los tres hosts.
- `bootstrap/app.go`, `handlers/public/` y `resources/views/public/` permiten el host público configurado, generan canonical, robots y sitemap para el apex y enlazan autenticación y navegación de plataforma al dominio de aplicación. Los cookies de producción siguen siendo Secure y limitados al host, y las rutas de autenticación y las URLs generadas desde la aplicación conservan su origen. Los assets se sirven por rutas del mismo host y el formulario comercial conserva su origen para CSRF. No se requiere CORS entre estos hosts para ese flujo.
- `mails/` configura Reply-To en los correos transaccionales. `tests/feature/seo_test.go` cubre la separación de los orígenes.
- Los cambios de repositorio esperan despliegue. Esta operación no ejecutó migraciones ni editó `DATABASE_URL`, las credenciales de Neon o `.env.prod`. El contenedor PostgreSQL que figura en la inspección SSH pertenece al despliegue activo observado y la tarea de DNS no valida qué base utiliza cada proceso.

## Verificación pública

| Prueba | Resultado |
| --- | --- |
| Delegación y resolución | Namecheap sigue autoritativo. El apex resuelve a Vercel, `app` al Droplet y `www` devuelve NXDOMAIN. |
| Apex por HTTP y HTTPS | HTTP 308 a HTTPS. HTTPS responde 404 `DEPLOYMENT_NOT_FOUND` en Vercel. |
| Aplicación por HTTP y HTTPS | HTTP 308 a HTTPS. HTTPS válido. `/`, `/up`, `/login` y `/forgot-password` devuelven 200. La landing desplegada aún anuncia el canonical de `app.nonify.app`. |
| WWW y estado del proxy | Comprobación pendiente tras activación. No se verificaron la ausencia de 521/522/525/526 ni el comportamiento del 301 en el borde. |
| Caché privada | Los endpoints de autenticación devolvieron `Vary: X-Inertia` y carecen de `CF-Cache-Status` en la ruta directa actual. La prueba de bypass autenticado y de HIT está pendiente de activación. |
| Staging | NXDOMAIN público. El origen rechaza el SNI de staging y devolvió 404 con SNI de aplicación y Host de staging. La prueba de acceso positivo por WireGuard y DNS dividido queda pendiente. |
| MCP | NXDOMAIN público. El origen rechaza el SNI de MCP y `https://app.nonify.app/mcp` devuelve 404. |
| Correo | MX, DKIM, DMARC y retorno comprobados en DNS. Entrega y recepción pendientes de validación con el proveedor. |

## Verificación local

Pasaron `go test -count=1 ./...` con PostgreSQL 16 efímero, `go vet ./...`, `go build ./...`, `bun run check`, `bun run types:check`, `bun run build`, `docker compose config --quiet` y `nginx -t` para las configuraciones de uno y tres hosts. Las pruebas de Go usaron Go 1.27.5 y una base aislada. La prueba Nginx usó certificados temporales locales.

## Corte pendiente y rollback

1. Preparar una versión aprobada con la configuración de ambos dominios. Emitir e instalar un certificado Let's Encrypt válido para los tres nombres. Para emitir el primer certificado antes del cambio de nameservers, usar DNS-01 en el proveedor que sigue siendo autoritativo o una delegación ACME específica. Tras el corte, usar renovación DNS-01 con un token de DNS limitado a esta zona y recarga de Nginx tras renovar.
2. Validar con una resolución directa al origen y SNI real que los tres nombres tienen TLS válido y que la landing, el formulario y los enlaces de autenticación funcionan. Habilitar Full (strict) tras esa comprobación. Comparar el inventario completo de Namecheap con Cloudflare justo antes de cambiar la delegación y coordinar la ventana de activación de Universal SSL.
3. En Namecheap, reemplazar los nameservers por `riya.ns.cloudflare.com` y `tom.ns.cloudflare.com`. Verificar zona activa, certificado del borde, 301 de WWW con ruta y query en un salto, TLS de los tres hosts, salud, caché pública y privada, DNS de correo y ausencia pública de staging y MCP. Evaluar HSTS por host después de verificar HTTPS. Restringir el tráfico directo de origen una vez probada la recuperación administrativa.
4. Si falla navegación, correo o TLS tras el corte, restablecer `dns1.registrar-servers.com` y `dns2.registrar-servers.com` en Namecheap y comprobar los ocho registros contra el respaldo. Conservar disponibles ambas configuraciones durante la propagación y verificar NS, MX, DKIM, DMARC y HTTPS de la aplicación desde varios resolvers. Si se habían aplicado reglas de firewall exclusivas para Cloudflare, restaurar primero el acceso web directo necesario para el rollback. El apex volverá al estado previo en Vercel, que en esta verificación devolvía 404.

## Integración sobre RC.2 + 017 (2026-12-18)

- La configuración Nginx conserva el bloqueo de rutas privadas en el apex y amplía la lista pública a las páginas de la feature 017: `/`, `/empresas`, `/comercios`, `/colaboradores`, `/precios`, `/preguntas-frecuentes`, `/recursos`, `/recursos/{slug}`, `/privacidad`, `/terminos`, `/merchants/{id}`, `/benefits/{id}`, `/demo-request`, `/request-demo`, `/robots.txt`, `/sitemap.xml`, `/llms.txt`, `/favicon.svg` y `/favicon.ico`, `/manifest.webmanifest`, `/build/assets/`, `/icons/`, `/images/` y `/fonts/`. Las rutas privadas (`/login`, `/app`, `/admin`, `/organization`, `/merchant`, `/up`, `/mcp`, `/enroll/...`) siguen bloqueadas en el apex y se sirven solo por `app.nonify.app`.
- Se preservan las cabeceras de caché de assets de `main`, `/cdn-cgi/`, HSTS en redirecciones y la cabecera HSTS de la aplicación sobre HTTPS. Los documentos legales siguen sujetos a `approved`/`published_pages` en la aplicación; Nginx no los publica por sí solo.
- `www.nonify.app` redirige con 301 a `https://nonify.app` conservando ruta y query; HTTP en el apex redirige con 308 a HTTPS.
- Cloudinary/CSP de 019 y el consentimiento de 017 se mantienen. Turnstile se incorpora en la integración comercial apilada sobre esta base (ver sección siguiente).
- Validación local de esta integración: `go test ./...`, `go vet ./...`, `gofmt`, `nginx -t` con uno y tres hosts, y prueba HTTP/HTTPS con backend simulado para redirecciones 301/308, bloqueo 404 de rutas privadas en apex y proxy de rutas públicas. No se modificó DNS, TLS, firewall ni infraestructura real; las reglas de zona pendiente, inventarios DNS/SSH y observaciones descritas en secciones anteriores son relevamientos/configuración previa de la cuenta, no cambios de esta integración.


## Integración comercial (2026-12-18)

- El formulario de demo agrega Turnstile opcional (se activa con `TURNSTILE_SITE_KEY` y `TURNSTILE_SECRET_KEY`), honeypot `company_website`, ventana antiduplicados de 10 minutos por correo normalizado y consentimiento de marketing separado y no preseleccionado.
- Turnstile requiere que la CSP Report-Only incluya `https://challenges.cloudflare.com` en `script-src`, `frame-src` y `connect-src`; el middleware de cabeceras lo incorpora. Cloudinary (`res.cloudinary.com`) y GA4 consentido (`googletagmanager.com`/`google-analytics.com`) se preservan.
- `/contacto` se agrega a las rutas públicas del apex en Nginx, con `noindex, follow` y fuera del sitemap. `/privacidad` y `/terminos` siguen sujetas a los gates de aprobación de 017 y no se publican.
- **Regla de redirección pendiente de Cloudflare:** antes de servir el apex con las páginas de 017 y contacto, actualizar la regla `Non-public apex paths to app host` (hoy redirige `/privacidad`, `/terminos` y `/contacto` al host de aplicación) para permitir también `/empresas`, `/comercios`, `/colaboradores`, `/precios`, `/preguntas-frecuentes`, `/recursos`, `/recursos/*`, `/llms.txt`, `/images/*`, `/fonts/*`, `/storage/merchants/*` y los archivos de descubrimiento existentes. No se aplicó ningún cambio de DNS ni de reglas de Cloudflare en esta integración.
- Los correos de leads se encolan después de persistir el prospecto; si el encolado falla, el lead permanece guardado y el error se registra sin datos sensibles. No se enviaron correos a prospectos reales en las validaciones.
- **Certificado y hook de renovación**: Nginx espera `${NONIFY_TLS_DIR}/cloudflare-fullchain.pem` y `${NONIFY_TLS_DIR}/cloudflare-privkey.pem` cubriendo `app.nonify.app`, `nonify.app` y `www.nonify.app`. El script `docker/scripts/reload-nonify-certificate.sh` asume la lineage `/etc/letsencrypt/live/nonify-cloudflare`, el directorio `/srv/nonify/config/tls` y el contenedor `nonify-prod-nginx-1`; se instala como deploy hook de certbot, valida con `nginx -t` y revierte los archivos previos si falla antes de recargar. Si se usan otras rutas o nombres, ajustar el script y el compose antes de habilitar la renovación. Para una ventana de corte, respaldar los certificados actuales y no eliminar `fullchain.pem`/`privkey.pem` hasta validar el nuevo bundle.
