# Validación de datos estructurados

## Validación interna (automatizada)

`tests/feature/seo_schema_test.go` verifica en el HTML público:

- JSON-LD parseable y sin valores nulos.
- Organization, WebSite, WebPage y SoftwareApplication en el homepage.
- Ausencia de `Offer`, `AggregateRating` y `Review` no respaldados.
- `sameAs` omitido cuando no hay perfiles verificados.
- FAQPage con las mismas preguntas que la FAQ visible.

## Validación externa

Schema Markup Validator: **pendiente**. No hay acceso de red garantizado en el entorno de
desarrollo local. Comando previsto:

```bash
curl -s http://localhost:8000/ > /tmp/nonify-home.html
# Cargar /tmp/nonify-home.html en https://validator.schema.org/
```

## Reglas de entidad

- Nonify: nombre, URL oficial, logotipo y descripción verificables.
- Dployar: desarrollador explícito en SoftwareApplication (`publisher`).
- Sin precios, valoraciones, testimonios ni perfiles no verificados.

## Ampliación 2026-12-17: `/precios`

El schema de `/precios` representa `SoftwareApplication` con un `Offer` real:

- `price`: `150000`, `priceCurrency`: `PYG`.
- `priceSpecification`: `UnitPriceSpecification` con `billingDuration: P1M`, `billingIncrement: 1`, `unitCode: MON` y `valueAddedTaxIncluded: false`.
- `description`: incluye hasta 15 colaboradores habilitados y el costo del adicional.

Limitaciones de elegibilidad: Google puede no mostrar resultados enriquecidos para `SoftwareApplication` aunque el marcado sea válido. No se incluyen valoraciones ni reseñas, por lo que no se esperan estrellas. No se prometen resultados enriquecidos. La validación externa en Schema Markup Validator sigue pendiente.
