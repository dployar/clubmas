# Contract: metadatos, Open Graph, Twitter Cards y JSON-LD

**Feature**: `017-seo-geo-brand-authority` · **Version**: 1.0 · **Date**: 2026-12-16

Toda página HTML pública debe declarar, en el HTML inicial del servidor, el siguiente contrato.

## Campos obligatorios por página

| Campo | Etiqueta | Regla |
|---|---|---|
| Title | `<title>` | Único y descriptivo; homepage 57 caracteres |
| Description | `<meta name="description">` | Única; homepage 146 caracteres |
| Canonical | `<link rel="canonical">` | Absoluta, host/esquema canónicos, sin query irrelevante |
| Robots | `<meta name="robots">` | `index, follow` público; `noindex, nofollow` privado |
| Open Graph | `og:type`, `og:site_name`, `og:title`, `og:description`, `og:image`, `og:image:alt` | Imagen 1200×630 |
| Twitter | `twitter:card`, `twitter:title`, `twitter:description`, `twitter:image` | `summary_large_image` |
| Favicons | `icon`, `apple-touch-icon`, `manifest` | Archivos existentes en `public/` |
| Language | `<html lang="es">` | Español de Paraguay |

Los valores provienen de un registro central. No se declaran como aprobados valores inventados: si
`04-titles-and-descriptions.csv` no está disponible, se usan borradores marcados y pendientes.

## JSON-LD por tipo de página

| Página | Schemas obligatorios | Schemas prohibidos |
|---|---|---|
| Todas | `Organization` (Nonify), `WebSite` | `AggregateRating`, `Review`, `Offer` sin aprobación |
| `/` | `WebPage`, `SoftwareApplication` | Precios, testimonios, clientes |
| Comerciales | `WebPage`, `BreadcrumbList` | Capacidades futuras como disponibles |
| FAQ | `WebPage`, `FAQPage` | Preguntas no visibles |
| Recursos | `WebPage`, `Article` o `BlogPosting` | Autoría inventada |
| Legales | `WebPage` | Afirmaciones de cumplimiento no aprobadas |
| Comercio/beneficio | `WebPage` | Datos personales del comercio no públicos |

## Reglas de entidad

1. `Organization` Nonify incluye `name`, `url`, `logo`, `description` y `sameAs` solo si hay
   perfiles verificados.
2. `WebSite` incluye `name`, `url`, `inLanguage` y `publisher` Nonify.
3. `SoftwareApplication` incluye `name`, `applicationCategory`, `operatingSystem: "Web"`, `url` y
   `publisher`/desarrollador Dployar con `https://dployar.com/`.
4. La relación Nonify–Dployar es la misma en footer, schema y `llms.txt`.
5. `FAQPage` se genera de la misma estructura que la FAQ visible; el conjunto de preguntas y
   respuestas debe ser idéntico.
6. Ningún schema incluye campos nulos, vacíos o con valores no verificables.

## Validación

- El JSON-LD debe parsear y no contener valores nulos (el paquete `head/jsonld` falla ante ellos).
- Schema Markup Validator: cero errores.
- Comparación schema vs. contenido visible: sin contradicciones.
- Pruebas de Go: unicidad de title/description, longitudes del homepage, `sameAs` vacío, FAQ
  visible == FAQPage, presencia de canonical/OG/Twitter en cada ruta pública.
