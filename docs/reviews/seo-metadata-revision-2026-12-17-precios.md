# Revisión de metadatos: nueva ruta `/precios`

**Fecha**: 2026-12-17 · **Estado**: página pendiente de aprobación editorial.

## Cambio

Se incorpora una novena entrada al registro de metadatos (`services/site/seo.go`) y al CSV
`04-titles-and-descriptions.csv`.

| Campo | Valor |
|---|---|
| Ruta | `/precios` |
| Title | Precios y planes de beneficios corporativos \| Nonify |
| Description | Conocé los precios de Nonify. Beneficios corporativos desde Gs. 150.000 + IVA al mes, con 30 días de prueba gratuita en Paraguay. |
| Longitudes | 52 / 129 |
| Canonical | https://nonify.app/precios |
| Approved | `false` |

## Reglas

- Las ocho rutas previamente aprobadas **no se modificaron**: `/`, `/empresas`, `/comercios`,
  `/colaboradores`, `/preguntas-frecuentes`, `/privacidad`, `/terminos` y `/recursos`.
- La página se sirve con `noindex, nofollow` mientras `Approved=false`.
- No se incluye en `sitemap.xml` hasta que `Approved=true` **y** `pricing` esté en
  `published_pages`.
- La prueba `TestApprovedMetadataCSVMatchesCode` verifica CSV, código y longitudes, y que las
  ocho rutas anteriores sigan aprobadas.
- `TestApprovedMetadataRendersInHTML` verifica que el HTML servido coincida con el registro.

El CSV original de la auditoría no estaba disponible; este archivo es la referencia editorial
actual y se regeneró desde el registro de metadatos.
