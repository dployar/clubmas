# Contract: archivos de contenido embebido

**Feature**: `017-seo-geo-brand-authority` · **Version**: 1.0 · **Date**: 2026-12-16

El contenido legal y educativo se versiona en `resources/content/` y se embebe en el binario. No es
editable por usuarios finales y nunca se interpreta como entrada no confiable.

## Estructura

```text
resources/content/
├── legal/
│   ├── index.json
│   ├── privacidad.html
│   └── terminos.html
└── recursos/
    ├── index.json
    ├── beneficios-corporativos-paraguay.html
    ├── fidelizacion-clientes.html
    └── bienestar-organizacional.html
```

## `legal/index.json`

| Campo | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `documents` | array | Sí | Al menos `privacidad` y `terminos` |
| `documents[].slug` | string | Sí | Único, `[a-z0-9-]+` |
| `documents[].title` | string | Sí | No vacío |
| `documents[].version` | string | Sí | Fecha ISO o semver |
| `documents[].approved` | bool | Sí | `false` ⇒ ruta 404 |
| `documents[].approved_at` | string? | Si aprobado | ISO-8601 |
| `documents[].approved_by` | string? | Si aprobado | Responsable |
| `documents[].updated_at` | string | Sí | Para `lastmod` |
| `documents[].file` | string | Sí | Archivo hermano, sin `..` |

## `recursos/index.json`

| Campo | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `articles` | array | Sí | Mínimo 3 aprobados para SC-008 |
| `articles[].slug` | string | Sí | URL `/recursos/{slug}` |
| `articles[].title` | string | Sí | Único |
| `articles[].description` | string | Sí | Única |
| `articles[].published_at` | string | Sí | ISO-8601 |
| `articles[].updated_at` | string | Sí | ISO-8601 |
| `articles[].approved` | bool | Sí | `false` ⇒ 404 y fuera del índice/sitemap |
| `articles[].file` | string | Sí | HTML hermano |
| `articles[].related_path` | string | Sí | Ruta comercial existente |
| `articles[].cta_label`, `cta_url` | string | Sí | CTA relacionado |

## Reglas del HTML

- Es HTML confiable de autor, renderizado con `template.HTML`; nunca se construye desde input de usuario.
- Sin scripts, iframes, formularios ni `style` inline no aprobados.
- Sin datos personales, credenciales ni información interna.
- Español, orientado a Paraguay, útil y verificable.
- Enlaces internos solo a rutas que responden 200; enlaces externos con `rel="noopener"` cuando abran pestaña.
- Encabezados jerárquicos: un solo `h1` por página, sin saltos de nivel.

## Compuertas y estados

```text
draft ──(aprobación del propietario)──> approved ──(flag de publicación)──> published (200)
   ^                                                  │
   └──────────────(revocación)────────────────────────┘
```

- `approved = true` pero `published_pages` sin la clave ⇒ 404 (aprobado pero no publicado).
- `approved = false` ⇒ 404 siempre, aunque el flag esté activo.
- Una página despublicada se retira del sitemap y de los enlaces del sitio.

## Validación automatizada

- Parseo de todos los JSON y verificación de campos obligatorios.
- `slug` único, `file` existente y sin traversal (`..`, absolutos).
- Al menos 3 artículos aprobados (cuando la feature esté completa).
- Cada `related_path` existe en el registro de rutas.
- Conteo de palabras ≥600 en páginas comerciales y >0 en artículos.
- FAQPage coincide exactamente con la FAQ visible.
