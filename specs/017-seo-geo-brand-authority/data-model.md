# Phase 1 Data Model: SEO, GEO, rendimiento y autoridad de marca

**Feature**: `017-seo-geo-brand-authority` · **Date**: 2026-12-16

La feature **no crea tablas ni migraciones**. Reutiliza `site_settings` (PostgreSQL) y añade
estructuras en memoria alimentadas por archivos embebidos, configuración y consultas existentes.
Cada entidad indica su origen: `DB` (existente), `FILE` (contenido embebido versionado), `DERIVED`
(se calcula en tiempo de petición) o `CONFIG` (variables de entorno / `head.Config`).

---

## 1. SiteSetting (DB, existente)

Modelo actual: `models.SiteSetting` (`key`, `value` JSON) en `services/site/settings.go`. La
entidad `SiteSetting` guarda la configuración pública bajo la clave `landing`; se amplía ese JSON
de forma retrocompatible:

| Campo | Tipo | Regla |
|---|---|---|
| `contact_email` | string | Email válido; por defecto `hola@nonify.app` |
| `contact_phone` | string | Visible solo si es un canal real verificado |
| `instagram`, `facebook` | string | Vacío = no se declara |
| `verified_profiles` | string[] | `sameAs` usa solo URLs presentes aquí y no vacías |
| `terms_url`, `privacy_url`, `faq_url` | string | Rutas internas canónicas |
| `featured_benefit_id` | int64 | Beneficio destacado existente |
| `published_pages` | string[] | Claves (`privacy`, `terms`, `commercial`, `resources`) cuyo contenido está aprobado y puede publicarse |
| `updated_at` | string (ISO-8601) | Se actualiza al guardar el JSON |

**Invariantes**: un campo ausente conserva el valor por defecto; `published_pages` solo lo
cambia el propietario desde el panel de contenido; ninguna URL de perfil se declara sin verificación.

**Precedencia de publicación**: una página se publica solo si su documento de contenido tiene
`approved = true` (fuente de verdad legal/editorial, versionada en archivo) **y** su clave figura
en `published_pages`. `published_pages` es el único interruptor de publicación y **no puede
habilitar** contenido cuyo archivo no esté aprobado. El panel de contenido solo alterna la
publicación; no aprueba textos.

---

## 2. SeoPage (DERIVED / CONFIG)

Metadatos de una ruta pública, registrados en `services/site/seo.go` y aplicados con `head.Merge`.

| Campo | Tipo | Regla |
|---|---|---|
| `path` | string | Ruta única, normalizada con `/` inicial |
| `title` | string | Único; homepage 57 caracteres según metadata aprobada |
| `description` | string | Única; homepage 146 caracteres |
| `type` | string | `website`, `article` u otro valor OG válido |
| `canonical` | *head.Canonical | Un host/esquema; por defecto `head.CurrentURL()` |
| `robots` | string | `index, follow` público; `noindex, nofollow` privado |
| `image` | head.Image | URL, alt, width 1200, height 630 |
| `schemas` | []head.Schema | JSON-LD válido, sin campos nulos |
| `sitemap` | bool | `true` solo para URLs públicas indexables |
| `approvalKey` | string | Clave de compuerta (`privacy`, `terms`, `commercial`, `resources`, vacío si pública) |
| `approved` | bool | Metadatos aprobados por el propietario; `false` = borrador y no se declara como aprobado |

**Validación**: `title` y `description` no vacíos y únicos entre páginas indexables; `canonical` no
puede apuntar a un host alternativo; una página con `robots` `noindex` no puede estar en el sitemap;
una página con `approvalKey` solo se sirve con 200 si la compuerta está aprobada.

---

## 3. OrganizationIdentity (CONFIG / DERIVED)

Entidad digital de Nonify y su relación con Dployar, en `services/site/schema.go`.

| Campo | Valor/Regla |
|---|---|
| `name` | `Nonify` |
| `url` | `https://nonify.app/` (host canónico) |
| `logo` | URL absoluta al logotipo aprobado |
| `description` | Descripción factual y no comercial ambigua |
| `developer` | `Dployar` con URL `https://dployar.com/` |
| `applicationCategory` | Categoría real de negocio (no inventada) |
| `sameAs` | Solo `verified_profiles`; omitido si está vacío |
| `contactPoint` | Email/URL reales de contacto |

**Invariantes**: sin precios, ratings, testimonios ni `aggregateRating`; sin perfiles no
verificados; la relación con Dployar es consistente en todas las superficies (footer, schema,
`llms.txt`).

---

## 4. FAQEntry (FILE / DERIVED)

Fuente única en `services/site/faq.go`, usada por la página visible y por FAQPage.

| Campo | Tipo | Regla |
|---|---|---|
| `id` | string | Estable y único |
| `category` | string | Agrupación visible |
| `question` | string | Única |
| `answer` | string | Texto plano o HTML seguro |
| `visible` | bool | Solo las visibles entran al schema |
| `schemaEligible` | bool | Requiere coincidencia exacta con lo visible |
| `source` | string | Referencia a la condición aprobada (constitución, política) |

**Validación**: el conjunto `visible && schemaEligible` debe ser idéntico al renderizado en
FAQPage; respuestas sobre precios solo con los valores vigentes aprobados.

---

## 5. LegalDocument (FILE)

Archivos en `resources/content/legal/` con metadatos en `index.json`.

| Campo | Tipo | Regla |
|---|---|---|
| `slug` | string | `privacidad` o `terminos` |
| `title` | string | Título visible |
| `version` | string | Fecha o semver |
| `approved` | bool | Debe ser `true` para responder 200 |
| `approved_at`, `approved_by` | string | Trazabilidad de la aprobación |
| `updated_at` | string | Para `lastmod` |
| `body` | HTML confiable | Embebido, no editable por usuarios |
| `corporate_info` | bool | Debe mostrar identidad y canales verificables |

**Transiciones**: `draft` → `approved` (solo el propietario, editando el archivo versionado) →
`published` (requiere `approved = true` y la clave en `published_pages`). Si se revoca la
aprobación, la ruta vuelve a 404 y se retira del sitemap; despublicar no borra el texto aprobado.

---

## 6. CommercialPage (FILE / DERIVED)

`/empresas`, `/comercios`, `/colaboradores`.

| Campo | Tipo | Regla |
|---|---|---|
| `audience` | enum | `empresa`, `comercio`, `colaborador` |
| `path` | string | Ruta única |
| `title`, `description`, `h1` | string | Únicos |
| `sections` | []Section | Contenido útil y original |
| `wordCount` | int | ≥600 palabras visibles |
| `cta` | CTA | Propio de la audiencia (demo, contacto comercial, acceso) |
| `linkedFrom` | string[] | Header y/o footer |
| `approved` | bool | Compuerta `published_pages` (clave `commercial`) |
| `sitemap` | bool | `true` solo si aprobada |

**Invariantes**: sin capacidades no disponibles, sin comercios o clientes ficticios, sin duplicar
texto entre audiencias.

---

## 7. ResourceArticle (FILE)

| Campo | Tipo | Regla |
|---|---|---|
| `slug` | string | URL estable `/recursos/{slug}` |
| `title`, `description` | string | Únicos |
| `published_at`, `updated_at` | string | Orden y `lastmod` |
| `approved` | bool | Compuerta `published_pages` (clave `resources`) |
| `body` | HTML confiable | Español, original, orientado a Paraguay |
| `relatedPath` | string | Página comercial enlazada |
| `cta` | CTA | Relacionado con el artículo |
| `sitemap` | bool | `true` si aprobado |

**Validación**: al menos tres artículos aprobados para SC-008; cada uno enlaza a un comercial y
aparece en el sitemap.

---

## 8. OfficialProfile (CONFIG)

| Campo | Tipo | Regla |
|---|---|---|
| `platform` | string | Nombre del canal |
| `url` | string | URL absoluta |
| `verified` | bool | Solo verificados cuentan |
| `checked_at` | string | Fecha de verificación |

**Invariante**: `sameAs` = perfiles con `verified = true`; si el conjunto está vacío, se omite la propiedad.

---

## 9. SitemapEntry (DERIVED)

| Campo | Tipo | Regla |
|---|---|---|
| `loc` | string | URL absoluta canónica |
| `lastmod` | string? | Solo si hay fecha real |
| `changefreq`, `priority` | string? | Opcionales; no inventar importancia |

**Invariante**: solo URLs públicas indexables (200, `index`, sin sesión). Nunca rutas de auth,
app, paneles, API ni contenido no aprobado.

---

## 10. RedirectRule (CONFIG)

| Campo | Tipo | Regla |
|---|---|---|
| `from` | string | Host o ruta de origen |
| `to` | string | Destino canónico |
| `status` | int | 308 permanente |
| `exclude` | string[] | Prefijos como `/cdn-cgi/` |
| `environment` | enum | `production`, `development` |

**Invariante**: no se redirige `/cdn-cgi/*`; `www` y `http` terminan en `https://nonify.app`.

---

## 11. SecurityHeaderPolicy (CONFIG / DERIVED)

| Cabecera | Valor | Condición |
|---|---|---|
| `Strict-Transport-Security` | `max-age=31536000` | Solo HTTPS; sin `includeSubDomains` |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Todas las respuestas |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=(), payment=(), usb=()` | Todas las respuestas |
| `Content-Security-Policy-Report-Only` | Política documentada | Fase de evaluación |
| `X-Frame-Options` | `SAMEORIGIN` | Middleware nativo |
| `X-Content-Type-Options` | `nosniff` | Middleware nativo |

**Invariante**: una respuesta autenticada o con datos personales no recibe caché pública.

---

## 12. AnalyticsProperty (CONFIG)

| Campo | Tipo | Regla |
|---|---|---|
| `provider` | enum | `search_console`, `bing`, `ga4` |
| `identifier` | string | ID o token desde entorno |
| `verification` | string | Meta tag solo si existe |
| `status` | enum | `configured`, `unavailable` |
| `consentRequired` | bool | GA4 solo con consentimiento |

**Invariante**: `status = unavailable` ⇒ las métricas se reportan como `null`, nunca como cero ni estimadas.

---

## 13. AuditMetric (DERIVED)

| Campo | Tipo | Regla |
|---|---|---|
| `name` | string | Health Score, URLs indexables, enlaces rotos, CWV, etc. |
| `baseline` | any | Valor de la auditoría 2026-12-16 (49/100, 1 URL) |
| `current` | any? | `null` si no hay fuente |
| `source` | string | Herramienta y fecha |
| `methodology` | string | Debe coincidir con la baseline para comparar |
| `status` | enum | `measured`, `pending`, `external_only` |

**Invariante**: posicionamiento, backlinks y citaciones de IA se etiquetan `external_only`; no se garantizan resultados.

---

## Relaciones

```text
SiteSetting (1) ── controls ──> LegalDocument, CommercialPage, ResourceArticle
OrganizationIdentity (1) ── sameAs ──> OfficialProfile (0..n)
FAQEntry (1..n) ── renders ──> FAQPage visible + JSON-LD
SeoPage (1) ── belongs to ──> PublicRoute (1)
SitemapEntry (0..n) ── derived from ──> SeoPage (indexable) + Merchant/Benefit activos
AnalyticsProperty (0..n) ── feeds ──> AuditMetric
SecurityHeaderPolicy (1) ── applies to ──> all HTTP responses
RedirectRule (0..n) ── normalizes ──> canonical host/scheme
```

## Reglas de privacidad

- Ningún dato personal en `SeoPage`, schema, sitemap, `llms.txt` ni códigos QR (SPR-005).
- `noindex` es adicional a la autorización, nunca su sustituto (SPR-006).
- Los logs no registran tokens CSRF ni datos de formularios más allá de lo necesario (SPR-003/004).
