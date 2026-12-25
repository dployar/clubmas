# Paquete editorial para aprobación del propietario

**Fecha:** 2026-12-21 · **Estado:** no publicado. Nada se activa automáticamente.
**Posicionamiento que no debe alterarse:** Nonify es una plataforma B2B2C de
beneficios corporativos, fidelización y cupones digitales. Los tres actores son
**empresas**, **colaboradores** y **comercios aliados**. Prioridad geográfica:
Paraguay, Asunción y Gran Asunción.

## Cómo aprobar

Cada página tiene un archivo fuente exacto y un SHA-256. El propietario revisa el
archivo indicado (es el contenido completo) y responde “aprobado” o pide cambios.
Este paquete no duplica el HTML para evitar que la copia y el original diverjan.
La metadata está transcripta completa abajo.

## 1. `/empresas`

| Campo | Valor |
|---|---|
| Archivo fuente | `resources/views/public/empresas.html` |
| SHA-256 | `4aa5db0ab730c378da7f6e3fe3415fa352db214325f74b6c110acb172a7ecc16` |
| Título | Nonify para empresas: beneficios corporativos |
| Descripción | Programas de beneficios, bienestar y fidelización para empresas, cooperativas y organizaciones en Paraguay. |
| Robots | `index, follow` |
| Sitemap | Sí, cuando se publique |
| Gate | `published_pages` debe incluir `commercial` (`Approved: true` en código) |
| Estado | 404 hoy |
| H1 / secciones | “Beneficios que tu equipo realmente usa”; Para quién es; Qué puede hacer tu organización; Cómo funciona; Bienestar y fidelización; Condiciones comerciales; Seguridad y datos; Qué podés medir; Cooperativas y asociaciones; FAQ |
| Evaluación | Coherente con B2B2C, tres actores y Paraguay. Precios tomados del servidor. Menciona “política de privacidad” como promesa: no enlaza a `/privacidad` porque aún no está publicada. |
| Decisión | [ ] Aprobar contenido · [ ] Aprobar metadata · [ ] Publicar (`commercial`) |

## 2. `/comercios`

| Campo | Valor |
|---|---|
| Archivo fuente | `resources/views/public/comercios.html` |
| SHA-256 | `71e4a0abf48d60b5b87d4c95e945bc88c5380008612fd0c78da64733985125ac` |
| Título | Nonify para comercios: sumá beneficios |
| Descripción | Ofrecé beneficios a comunidades de colaboradores y fidelizá clientes con Nonify. Afiliación de comercios en Paraguay. |
| Robots | `index, follow` |
| Sitemap | Sí, cuando se publique |
| Gate | `commercial` |
| Estado | 404 hoy |
| H1 / secciones | “Llegá a comunidades de colaboradores y fidelizá clientes”; Por qué participar; Portal de comercio; Cómo empezar; Condiciones de afiliación; Trato neutral; Contacto; Casos de uso; Qué no hace Nonify; Requisitos; FAQ |
| Evaluación | Coherente con “comercios aliados”, afiliación gratuita y sin comisión en lanzamiento. Usa `hola@nonify.app`. No promete volumen ni resultados. |
| Decisión | [ ] Aprobar contenido · [ ] Aprobar metadata · [ ] Publicar (`commercial`) |

## 3. `/colaboradores`

| Campo | Valor |
|---|---|
| Archivo fuente | `resources/views/public/colaboradores.html` |
| SHA-256 | `9259c8f77937a1d0f0255ec7eba1761762448a2b8dd9689073e839bcb50bffd0` |
| Título | Nonify para colaboradores: tus beneficios |
| Descripción | Descubrí cómo acceder a tus beneficios, cupones y puntos de Nonify desde cualquier dispositivo en Paraguay. |
| Robots | `index, follow` |
| Sitemap | Sí, cuando se publique |
| Gate | `commercial` |
| Estado | 404 hoy |
| H1 / secciones | “Tus beneficios, en un solo lugar”; Qué es Nonify; Cómo acceder; Cómo usar tus beneficios; Condiciones; Puntos; FAQ; Seguridad; Cupón que no funciona; Catálogo; Privacidad |
| Evaluación | Coherente con el rol colaborador. Menciona “puntos” de forma condicional (“puede haber”). Enlaza `hola@nonify.app` para derechos de datos. La referencia a “política de privacidad publicada por tu organización” conviene coordinarla con el DPA empresarial. |
| Decisión | [ ] Aprobar contenido · [ ] Aprobar metadata · [ ] Publicar (`commercial`) |

## 4. `/precios`

| Campo | Valor |
|---|---|
| Archivo fuente | `resources/views/public/precios.html` |
| SHA-256 | `66c11f8b0acc77b6461b16e9f6597f7927752b125551365302d1cbfd6157558d` |
| Título | Precios y planes de beneficios corporativos \| Nonify |
| Descripción | Conocé los precios de Nonify. Beneficios corporativos desde Gs. 150.000 + IVA al mes, con 30 días de prueba gratuita en Paraguay. |
| Robots actual | `noindex, nofollow` (excepción editorial) |
| Sitemap | No se anuncia hasta aprobar |
| Gate | `Approved: false` en `services/site/seo.go` + `published_pages` debe incluir `pricing` |
| Estado | 200, con aviso “Página en revisión editorial” |
| Contenido | Mínimo Gs. 150.000 + IVA (15 incluidos); adicional Gs. 10.000 + IVA; 10% anual; calculadora; 30 días de prueba sin conversión; renovación solo expresa; cancelación al final del período |
| Evaluación | Los importes coinciden con `services/billing/terms.go` y con la matriz comercial. No hay promesa de resultados. Para indexar falta aprobar metadata y contenido. |
| Decisión | [ ] Aprobar contenido · [ ] Aprobar metadata · [ ] Autorizar indexación |

## 5. `/recursos` y artículos

| Artículo | Título | Descripción | `approved` | SHA-256 |
|---|---|---|---|---|
| `beneficios-corporativos-paraguay` | Cómo diseñar un programa de beneficios corporativos en Paraguay | Claves para definir segmentos, presupuesto, reglas y medición de un programa de beneficios para equipos en Paraguay. | `false` | `b8ba4b44c9decbd9661cdd1139281a4d079c1622b9f57432ea30043422a8ae1d` |
| `fidelizacion-clientes` | Fidelización de clientes: qué medir antes de sumar puntos | Por qué definir objetivos, recurrencia y costos antes de implementar un programa de fidelización. | `false` | `d3426f1a320f8b6143cc204ab044be6b4182924320af62a427e89deaf0ae0ee1` |
| `bienestar-organizacional` | Bienestar organizacional: del beneficio aislado al programa | Cómo pasar de descuentos sueltos a un programa de bienestar medible para colaboradores. | `false` | `00d6c51584f40ce10060ef61a1071c55119b067ee3b52c8b67c4902835479f63` |

- Índice: `resources/content/recursos/index.json`
  (`68cfce1cfca1aa6de50be34fd75e974f51dffe9bd0c2816378c575d895d3f499`).
- Metadata del índice `/recursos`: título “Recursos sobre beneficios corporativos”;
  descripción “Guías y artículos sobre beneficios para equipos, fidelización de
  clientes y bienestar organizacional en Paraguay.”; robots `index, follow`;
  gate `resources`.
- Estado: `/recursos` y artículos 404 hasta publicar `resources` y aprobar cada artículo.
- Evaluación: los tres artículos son educativos, sin testimonios ni métricas inventadas,
  y priorizan Paraguay. El de fidelización apunta a `/comercios` y el de bienestar a
  `/colaboradores`.
- Decisión: [ ] Aprobar cada artículo · [ ] Publicar `resources`

## Consistencia global

- [ ] Los tres actores aparecen nombrados como empresas, colaboradores y comercios aliados.
- [ ] No se afirma que Nonify sea una app nativa ni un procesador de pagos.
- [ ] Los precios salen de la fuente única del servidor.
- [ ] Paraguay / Asunción / Gran Asunción están priorizados sin excluir cooperativas.
- [ ] No se publica ningún documento legal sin aprobación.
- [ ] GA4 no se activa.

## Regla de activación

La publicación es una operación de configuración en el panel de administración
(`published_pages`), salvo `/precios`, que además requiere cambiar `Approved` en
`services/site/seo.go` (cambio de código) y los artículos, que requieren
`approved=true` en `resources/content/recursos/index.json` (cambio de código).
No se ejecuta ninguna activación hasta la aprobación del propietario.
