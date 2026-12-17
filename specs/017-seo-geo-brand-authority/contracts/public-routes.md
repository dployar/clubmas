# Contract: superficie pública de Nonify

**Feature**: `017-seo-geo-brand-authority` · **Version**: 1.0 · **Date**: 2026-12-16

Este contrato define el comportamiento observable de las rutas HTTP públicas. Cualquier cambio de
status, `Content-Type`, indexabilidad o inclusión en sitemap debe reflejarse aquí y en las pruebas.

## Convenciones

- Host canónico: `https://nonify.app` (sin `www`, sin `http`).
- `GET` y `HEAD` responden igual en status y cabeceras.
- Una ruta pública indexable responde 200, HTML con `robots: index, follow` y aparece en el sitemap.
- Una ruta privada o de autenticación responde con `noindex, nofollow` y **no** aparece en el sitemap.
- Una ruta inexistente responde **404 real** (no 200 ni redirect).
- El contenido no aprobado responde 404 y no se enlaza desde navegación, footer ni sitemap.
- Los datos personales nunca aparecen en URLs, metadatos, schema, sitemap ni `llms.txt`.

## Rutas públicas de contenido

| Método | Ruta | Handler | Status | Content-Type | Indexable | Sitemap | Compuerta |
|---|---|---|---|---|---|---|---|
| GET | `/` | `Home` | 200 | `text/html` | Sí | Sí | — |
| GET | `/empresas` | `Empresas` | 200 / 404 | `text/html` | Sí si aprobada | Sí si 200 | `published_pages: commercial` |
| GET | `/comercios` | `Comercios` | 200 / 404 | `text/html` | Sí si aprobada | Sí si 200 | `published_pages: commercial` |
| GET | `/colaboradores` | `Colaboradores` | 200 / 404 | `text/html` | Sí si aprobada | Sí si 200 | `published_pages: commercial` |
| GET | `/preguntas-frecuentes` | `FAQ` | 200 | `text/html` | Sí | Sí | — |
| GET | `/privacidad` | `Privacy` | 200 / 404 | `text/html` | Sí si aprobada | Sí si 200 | `published_pages: privacy` |
| GET | `/terminos` | `Terms` | 200 / 404 | `text/html` | Sí si aprobada | Sí si 200 | `published_pages: terms` |
| GET | `/recursos` | `ResourcesIndex` | 200 / 404 | `text/html` | Sí si aprobado | Sí si 200 | `published_pages: resources` |
| GET | `/recursos/{slug}` | `ResourceShow` | 200 / 404 | `text/html` | Sí si aprobado | Sí si 200 | `published_pages: resources` |

## Rutas públicas dinámicas existentes

| Método | Ruta | Status | Regla |
|---|---|---|---|
| GET | `/merchants/{merchant}` | 200 / 404 | 200 solo si el comercio está activo |
| GET | `/benefits/{benefit}` | 200 / 404 | 200 solo si el beneficio es visible (publicado, vigente, comercio activo) |
| POST | `/demo-request` | Según handler existente | Throttle `commercial-leads`; CSRF obligatorio |
| POST | `/request-demo` | Según handler existente | Alias del anterior |

## Rutas de descubrimiento

| Método | Ruta | Status | Content-Type | Regla |
|---|---|---|---|---|
| GET | `/robots.txt` | 200 | `text/plain; charset=utf-8` | Permite rastrear HTML con `noindex`; declara sitemap; política de IA documentada |
| GET | `/sitemap.xml` | 200 | `application/xml; charset=utf-8` | Solo URLs públicas indexables y 200 |
| GET | `/llms.txt` | 200 | `text/plain; charset=utf-8` | Contenido factual, enlaces válidos, sin datos privados |
| GET | `/images/og/nonify-og-1200x630.png` | 200 | `image/png` | 1200×630 px |

## Rutas privadas y de autenticación (no indexables)

| Grupo | Rutas | `robots` | Nota |
|---|---|---|---|
| Invitado | `/login`, `/forgot-password`, `/reset-password/{token}`, `/register`, `/register/{token}` | `noindex, nofollow` | Añadir `WithHead` al grupo |
| Autenticado | `/logout`, `/verify-email*` | `noindex, nofollow` | |
| App beneficiario | `/app/*` | `noindex, nofollow` | Autorización real |
| Organización | `/organization/*` | `noindex, nofollow` | Aislamiento multiempresa |
| Comercio | `/merchant/*` | `noindex, nofollow` | |
| Admin | `/admin/*` | `noindex, nofollow` | |
| API | `/api/*` | No HTML | No se publica en sitemap |

## 404

- Cualquier ruta no registrada responde 404 con la página de error.
- La página de error incluye `noindex`.
- Un recurso eliminado, desaprobado o no visible responde 404, nunca un 200 vacío.
