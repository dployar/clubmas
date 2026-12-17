# Phase 0 Research: SEO, GEO, rendimiento web y autoridad de marca

**Feature**: `017-seo-geo-brand-authority` · **Date**: 2026-12-16

Este documento resuelve las incógnitas técnicas del *Technical Context*. Cada decisión incluye
razón, alternativas consideradas y dependencias. No se inventan valores comerciales, legales ni
métricas: cuando una fuente no está disponible, se registra la dependencia.

---

## D-01. Renderizado de la superficie pública

**Decision**: Mantener vistas server-side de Laravel Go (`resources/views/public/*.html`) para
landing, páginas comerciales, legales, FAQ, recursos, comercios y beneficios. La aplicación
autenticada sigue en Inertia/Vue.

**Rationale**: Los rastreadores y asistentes leen el HTML inicial. El paquete `head` renderiza
metadatos y JSON-LD en servidor para vistas e Inertia, pero una página de contenido no necesita
hidratación ni estado de sesión. Es el patrón ya usado por `home.html`, `merchant.html` y
`benefit.html`, y evita añadir SSR de Node al despliegue.

**Alternatives considered**:
- Inertia + SSR para todo: requiere un proceso Node adicional y no aporta interactividad a páginas de contenido.
- Sitio estático separado: pierde el sitemap dinámico de comercios/beneficios y la sesión del formulario de demo.
- Renderizado en cliente: inaceptable para SEO/GEO.

**Dependencies**: Ninguna.

---

## D-02. Registro central de metadatos y canonicalización

**Decision**: Crear `services/site/seo.go` con un registro por ruta que devuelva `head.Head`
(title, description, type, robots, schemas, image). Los defaults globales viven en
`bootstrap/app.go` (`Head.Defaults`): descripción, canonical `head.CurrentURL()`, `og:type`,
`og:site_name`, Twitter Card `summary_large_image`, `robots: index, follow`, imagen social
1200×630, iconos, manifest, preconnect y schemas Organization/WebSite. Cada handler hace
`head.Merge` con los valores de su ruta.

**Rationale**: Una única fuente evita títulos duplicados, canonical ausentes y divergencias entre
página, Open Graph y JSON-LD. `head.CurrentURL()` ya respeta el host/esquema de la petición; con
`TrustHosts` y proxies configurados, el canonical queda en `https://nonify.app`.

**Alternatives considered**:
- Valores dispersos en cada plantilla: se desincronizan y son imposibles de testear.
- Canonical fijo hardcodeado: rompe entornos locales y pruebas.

**Dependencies**: `04-titles-and-descriptions.csv` no está en el repositorio. Los valores de
metadatos se redactan como borrador y se marcan pendientes de aprobación; las pruebas exigen
unicidad y, para el homepage, 57 caracteres de title y 146 de descripción cuando el CSV aprobado
esté disponible. No se presentan como aprobados valores inventados.

---

## D-03. Datos estructurados y entidad digital

**Decision**: Usar `head/jsonld` para Organization, WebSite, WebPage y FAQPage, y `jsonld.Thing`
para SoftwareApplication. Definir en `services/site/schema.go`:
- `Organization` Nonify: nombre, URL, logo, descripción y perfiles verificados.
- `WebSite` Nonify: nombre, URL, idioma `es-PY` y publisher Nonify.
- `WebPage` por ruta: nombre, descripción, URL y `isPartOf` WebSite.
- `SoftwareApplication`: nombre Nonify, categoría de negocio, sistema operativo web, URL y
  publisher/desarrollador Dployar con su URL.
- `FAQPage` solo cuando la FAQ visible existe, generado desde la misma estructura que la pinta.

`sameAs` se omite si no hay perfiles verificados. No se incluyen precios, valoraciones, testimonios
ni funcionalidades no disponibles.

**Rationale**: El paquete de la versión instalada ya soporta estos tipos y valida campos vacíos.
La relación Nonify–Dployar queda explícita sin contradecir la marca.

**Alternatives for sameAs**: declarar perfiles no verificados (rechazado por FR-031 y por el riesgo de entidad falsa).

**Dependencies**: Confirmación de perfiles oficiales por el propietario.

---

## D-04. Almacenamiento y aprobación del contenido editorial

**Decision**: Guardar textos legales y artículos en `resources/content/` como archivos HTML
confiables embebidos con `//go:embed`, con metadatos en JSON (`index.json`) que incluyan
`approved`, `version`, `updated_at` y `slug`. Los flags de publicación por página se guardan en el
JSON del `SiteSetting` existente (`landing`), editable desde el panel de contenido. Una página no
aprobada responde 404 y se registra como dependencia; no se publica una declaración legal
inventada.

**Rationale**: Los textos legales y comerciales requieren aprobación explícita (FR-006, FR-052,
FR-079). Versionarlos en Git deja trazabilidad y evita que una edición accidental del panel publique
texto no aprobado. No requiere migración (la constitución exige justificar cambios de base de
datos).

**Alternatives considered**:
- Tabla nueva `content_pages`: migración y superficie de edición; se descarta salvo necesidad aprobada.
- Markdown: exigiría una dependencia de renderizado; el HTML confiable embebido se renderiza con `template.HTML`.
- Texto en plantillas Go: difícil de revisar y de contar palabras.

**Dependencies**: Aprobación del propietario para textos legales, comerciales y educativos.

---

## D-05. Cabeceras de seguridad

**Decision**: Implementar `middleware.SecurityHeaders` como middleware global de la aplicación:
- `Strict-Transport-Security: max-age=31536000` solo en respuestas HTTPS (sin `includeSubDomains`).
- `Referrer-Policy: strict-origin-when-cross-origin`.
- `Permissions-Policy: camera=(), microphone=(), geolocation=(), payment=(), usb=()`.
- `Content-Security-Policy-Report-Only` inicial, con directivas compatibles con Vite y Bunny Fonts;
  la política de aplicación (*enforce*) se habilita solo después de verificar que no rompe la app.

Nginx añade HSTS en la redirección HTTP→HTTPS y no duplica las cabeceras que ya envía la app.
`X-Frame-Options` y `X-Content-Type-Options` siguen a cargo del middleware nativo `SecurityHeaders`.

**Rationale**: Se prueba en `go test` sin depender de Nginx ni de Cloudflare; se evita una
dependencia nueva. La CSP se evalúa antes de aplicarla (FR-038) y no se debilita ninguna protección
existente.

**Alternatives considered**:
- `unrolled/secure` (sugerido por la documentación): dependencia externa innecesaria para cuatro cabeceras.
- Solo Nginx: no se puede verificar en tests de aplicación y deja fuera entornos sin proxy.

**Dependencies**: Cloudflare puede añadir HSTS; se debe comprobar que no se duplique el valor.

---

## D-06. Redirecciones, host canónico y `/cdn-cgi/`

**Decision**: En producción, Nginx redirige `www.nonify.app` y cualquier host alternativo a
`https://nonify.app` con 308, y excluye `^~ /cdn-cgi/` de esa redirección. El canonical de la app
usa el host/esquema de la petición confiable. `includeSubDomains` queda deshabilitado.

**Rationale**: Un único host/esquema evita contenido duplicado y errores de HSTS en subdominios aún
no verificados (FR-039, FR-040). `/cdn-cgi/` es servido por Cloudflare y no debe redirigirse.

**Alternatives considered**: Redirigir en la aplicación (funciona en local, pero no cubre respuestas generadas por Nginx). Se combinan: Nginx para el borde, app para canonical.

**Dependencies**: Acceso y autorización sobre Cloudflare/DNS.

---

## D-07. Caché de estáticos y de respuestas

**Decision**:
- `/build/` y recursos con hash: `Cache-Control: public, max-age=31536000, immutable`.
- `/images/`: `public, max-age=2592000`.
- Respuestas HTML y privadas: sin caché pública (`no-cache` o `private` según corresponda).
- En Nginx, usar `proxy_hide_header Cache-Control` antes de `add_header` para no duplicar valores.

**Rationale**: Cumple FR-059/FR-060 y evita que una respuesta autenticada quede en caché compartida.
El framework ya marca flujos SSE como `no-cache`; no se toca.

**Alternatives needed**: `middleware.CacheHeaders` para respuestas públicas concretas; no se usa en rutas con sesión.

**Dependencies**: Ninguna.

---

## D-08. Tipografías y rendimiento

**Decision**: Una única estrategia de carga en el layout compartido: `preconnect` a
`fonts.bunny.net` y una sola hoja con Inter (interfaz) y Space Grotesk (encabezados), según
`docs/design-system.md`. Eliminar la hoja duplicada de `home.html` y las familias Instrument de
`app.html`.

**Rationale**: FR-056 prohíbe cargas duplicadas y la identidad aprobada es Inter + Space Grotesk. Una
sola hoja reduce requests y evita FOUT inconsistente.

**Alternatives considered**: auto-hospedar fuentes (mejor privacidad/rendimiento, pero añade archivos y licencias); se puede evaluar después si el presupuesto lo justifica.

**Dependencies**: Ninguna.

---

## D-09. Imagen social, favicons e iconos

**Decision**: Crear `public/images/og/nonify-og-1200x630.png` (PNG real de 1200×630) a partir de una
fuente SVG versionada, y referenciarla en los defaults de `head.Images` con `Width`, `Height` y
`Alt`. Mantener los favicons existentes (`favicon.ico`, `favicon.svg`, `apple-touch-icon.png`,
16/32/48, 192/512) y declararlos en el layout.

**Rationale**: FR-022 y US3.6 exigen HTTP 200 y dimensiones verificables. Una prueba de Go puede
decodificar la imagen y comprobar el tamaño, evitando una regresión silenciosa.

**Alternatives considered**: generar la imagen en tiempo de petición (coste y caché innecesarios); usar solo SVG (no garantiza 1200×630 ni soporte universal en tarjetas sociales).

**Dependencies**: Diseño aprobado de la imagen; se genera con la identidad Nonify.

---

## D-10. `robots.txt` y política de sistemas de IA

**Decision**:
- `User-agent: *` con `Allow: /` y sin bloquear rutas HTML privadas que llevan `noindex`, para que
  los buscadores puedan leer la directiva (FR-019). La autorización sigue siendo la protección real.
- Grupos explícitos para agentes de búsqueda/recuperación (por ejemplo `OAI-SearchBot`,
  `PerplexityBot`, `Google-Extended` según su semántica) y para rastreadores de entrenamiento,
  con una política documentada. Por defecto se mantiene el comportamiento actual (permitir);
  restringir entrenamiento es una decisión configurable del propietario.
- `Sitemap: https://nonify.app/sitemap.xml`.

**Rationale**: Distingue rastreo, indexación y uso de contenido (FR-076) sin romper GEO. Bloquear
todo el sitio a los agentes de IA tendría el efecto contrario al objetivo de la feature.

**Alternatives considered**: `Disallow` total para bots de IA (rechazado: elimina el canal GEO); sin grupos específicos (no cumple FR-076).

**Dependencies**: Decisión del propietario sobre entrenamiento; se documenta como configuración.

---

## D-11. `sitemap.xml`

**Decision**: Extender el handler existente para incluir `/`, las páginas comerciales publicadas,
FAQ, recursos aprobados, legales aprobadas, y las páginas activas de comercios y beneficios
visibles. Excluir login/registro/app/paneles y cualquier contenido no aprobado. Usar `loc`
absoluto sobre el host canónico y `lastmod` del contenido cuando exista.

**Rationale**: FR-017 y US3.3. El sitemap actual solo incluye `/`, comercios y beneficios.

**Alternatives considered**: sitemap estático (se desactualiza con los comercios); sitemap index separado (innecesario a esta escala).

**Dependencies**: Ninguna.

---

## D-12. `llms.txt`

**Decision**: Ruta dinámica `/llms.txt` que responde `text/plain; charset=utf-8` con: nombre y
definición de Nonify, relación con Dployar, páginas oficiales con enlaces absolutos, condiciones
comerciales aprobadas y preguntas frecuentes resumidas desde la fuente única de FAQ. Sin datos
privados, credenciales ni documentación interna.

**Rationale**: FR-070/FR-071/FR-077 y US9. La ruta dinámica conoce el host canónico y comparte
contenido con la FAQ y el schema, evitando contradicciones.

**Alternatives considered**: archivo estático en `public/` (se desactualiza y no comparte fuente con la FAQ).

**Dependencies**: Contenido aprobado.

---

## D-13. Páginas legales, FAQ, comerciales y recursos

**Decision**:
- `/privacidad` y `/terminos`: vistas de contenido con textos aprobados; 404 mientras no haya aprobación, registrada como dependencia.
- `/preguntas-frecuentes`: FAQ visible generada desde `services/site/faq.go`, con FAQPage JSON-LD.
- `/empresas`, `/comercios`, `/colaboradores`: páginas de audiencia con ≥600 palabras, H1, metadata, CTA y enlaces desde header/footer.
- `/recursos` y `/recursos/{slug}`: índice y artículos embebidos aprobados, cada uno enlazado al comercial correspondiente.

**Rationale**: Cubre US1, US6, US9 y US10. Una fuente única para FAQ garantiza que el JSON-LD
coincida exactamente con lo visible (FR-075).

**Alternatives considered**: FAQ en cada plantilla (divergencia entre visible y schema); artículos en base de datos (migración innecesaria).

**Dependencies**: Aprobación del propietario; redacción de borradores.

---

## D-14. Móvil y accesibilidad

**Decision**: Centralizar estilos en `resources/css/app.css` y el layout público; eliminar el CSS
inline de la landing; usar grids con `min-width: 0`, `max-width: 100%` en medios,
`overflow-wrap: anywhere` en textos largos y ajustes en `≤380px`. Verificar a 320, 375 y 390 px con
un test Playwright que compruebe `documentElement.scrollWidth <= window.innerWidth`, además de
navegación y formulario operables. Mantener foco visible y contraste AA.

**Rationale**: FR-007 a FR-010 y NFR-005. El overflow actual proviene de paddings fijos y de hijos
de grid sin `min-width: 0`.

**Alternatives considered**: `overflow-x: hidden` global (oculta el defecto en lugar de corregirlo; rechazado).

**Dependencies**: Playwright como devDependency.

---

## D-15. Analítica, verificación y monitoreo

**Decision**: Añadir meta de verificación de Google/Bing desde variables de entorno cuando existan.
Cargar GA4 solo si hay `GA4_MEASUREMENT_ID` y consentimiento; medir la solicitud de demo como evento
comercial. Registrar métricas no disponibles como `null` en el documento de reevaluación. Enviar
sitemap a buscadores autorizados. No inventar datos.

**Rationale**: FR-089 a FR-097 y US12. Respeta privacidad y consentimiento.

**Alternatives considered**: cargar GA4 siempre (viola consentimiento y añade datos personales innecesarios).

**Dependencies**: Credenciales del propietario para Search Console, Bing Webmaster Tools y GA4.

---

## D-16. Reevaluación y prevención de regresiones

**Decision**: Documentar una línea de base (Health Score 49/100, una URL indexable, enlaces legales
404, overflow móvil, metadatos incompletos) y un procedimiento reproducible para el 2027-01-15 con
las seis consultas de descubrimiento y las mismas dimensiones. Distinguir indicadores externos
(posicionamiento, backlinks, citaciones de IA) de resultados garantizados, y marcar tareas no
desplegadas.

**Rationale**: US13 y SC-017/SC-018. Sin una metodología idéntica, la comparación no es válida.

**Alternatives considered**: reportar solo impresiones subjetivas o métricas de plataformas distintas (no comparables).

**Dependencies**: Acceso a las herramientas de auditoría y a Search Console/GA4.

---

## D-17. Estrategia de pruebas

**Decision**:
- Feature tests de Go: status y contenido de rutas públicas, `noindex` en rutas privadas, cabeceras de seguridad, canonical/OG/Twitter, sitemap/robots/llms, 404 real, gating de aprobación, FAQ visible == FAQPage y dimensiones de la imagen social.
- Unit tests de `services/site`: unicidad de metadatos, longitudes del homepage, `sameAs` vacío sin perfiles, conteo ≥600 palabras.
- Frontend: `bun run types:check`, `bun run check`, `bun run build`.
- E2E móvil: Playwright en 320/375/390.
- Manual/externo: Schema Markup Validator, Lighthouse antes/después, Search Console/Bing/GA4.

**Rationale**: Cubre los flujos críticos exigidos por la constitución y separa lo automatizable de lo que depende de credenciales externas.

**Alternatives considered**: solo pruebas manuales (no reproducibles).

**Dependencies**: Credenciales para las validaciones externas.

---

## Registro de dependencias abiertas

| Dependencia | Estado | Impacto |
|---|---|---|
| Aprobación de textos legales | Pendiente del propietario | `/privacidad` y `/terminos` no se publican como definitivos |
| Aprobación de contenido comercial y educativo | Pendiente del propietario | Páginas y artículos no aprobados responden 404 |
| `04-titles-and-descriptions.csv` | No disponible | Metadatos en borrador; no se declaran aprobados |
| Perfiles oficiales verificados | Por confirmar | `sameAs` se omite si no existen |
| Search Console / Bing / GA4 | Credenciales del propietario | Métricas quedan en `null` hasta configurarse |
| Cloudflare / DNS / Nginx de producción | Requiere autorización | Redirecciones y HSTS no se despliegan sin aprobación |
| Acceso a `dployar.com` | Externo, requiere autorización | US11 queda como acción externa documentada |
