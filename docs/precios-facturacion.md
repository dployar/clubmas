# Modelo de precios y facturación

Este documento describe cómo Nonify calcula y registra la facturación de las
instituciones. La implementación vive en `services/billing` y la configuración
comercial en la tabla `pricing_plans`.

## Condiciones comerciales (`pricing_plans`)

Cada fila es una **versión** de las condiciones comerciales. Una versión tiene:

| Campo | Descripción |
|-------|-------------|
| `organization_id` | `NULL` para la tarifa global; con valor, acuerdo particular. |
| `benefit_program_kind` | `NULL` para todos los programas; si no, solo ese tipo. |
| `minimum_fee` | Mínimo mensual por organización (entero en PYG). |
| `included_members` | Colaboradores incluidos en el mínimo. |
| `price_per_member` | Precio por colaborador adicional. |
| `annual_discount_percent` | Descuento por pago anual anticipado (10–100). |
| `protection_months` | Meses de protección de la tarifa contratada (12–60). |
| `currency` | `PYG`. |
| `notes` / `created_by` | Motivo y autor del cambio. |
| `starts_at` / `ends_at` | Vigencia. `ends_at` nulo significa vigente. |

Reglas:

- No puede haber dos versiones vigentes del mismo alcance.
- Crear una versión nueva finaliza la anterior en la misma operación.
- Una versión finalizada no se edita: se crea otra.
- Los valores iniciales son Gs. 150.000 de mínimo, 15 incluidos, Gs. 10.000 por
  adicional, 10 % de descuento anual y 12 meses de protección.

## Precedencia de tarifas

Al cerrar un período se resuelven dos cosas por separado:

1. **Condiciones de la organización** (mínimo, incluidos, descuento, protección):
   acuerdo particular de la organización, tarifa global o, si no existe ninguna,
   la configuración inicial.
2. **Precio del excedente por programa**: tarifa particular de la organización
   para ese tipo de programa, tarifa particular de ese programa a nivel global,
   o el precio de las condiciones de la organización.

## Cálculo (`services/billing/calculator.go`)

La función `Calculate` es pura y no consulta la base de datos:

```text
members   = Σ colaboradores activos al corte
incluidos = minimum_fee cubre hasta included_members
excedente = Σ max(0, miembros del programa − incluidos asignados)
subtotal  = minimum_fee + Σ (excedente × precio del programa)
descuento = pago anual completo ? subtotal × annual_discount_percent / 100 : 0
total     = subtotal − descuento
```

Detalles:

- Todos los importes son enteros (`int64`) en guaraníes; el descuento trunca
  hacia abajo.
- El mínimo se aplica **una sola vez** por organización y período.
- Los colaboradores incluidos se asignan a los programas en orden determinista
  (tipo de programa y luego identificador); solo el excedente se cobra.
- Los colaboradores suspendidos, desactivados o activados después del corte no
  se cuentan.

## Períodos y snapshots

- Suscripción mensual: un período por mes.
- Suscripción anual: un único período de doce meses.
- Al cerrar el período se guarda `billing_records.terms_snapshot` con las
  condiciones aplicadas y las líneas en `billing_records.line_items`.
- Un registro emitido es inmutable: un cambio posterior de tarifa no lo
  reescribe.

## Protección de condiciones

Al aceptar comercialmente, la suscripción guarda `terms_snapshot` y
`protected_until` (`protection_months` desde la aceptación). Mientras la
protección esté vigente, el cierre usa las condiciones aceptadas aunque cambie
la tarifa global. Al vencer, vuelve a regir la tarifa vigente.

## Pago anual

`subscriptions.annual_prepaid_at` se registra solo cuando se confirma el pago
anticipado completo del período anual. Un pago parcial no habilita el descuento.

## Auditoría

Cada creación o finalización de tarifa queda en `audit_logs` con autor, fecha,
valores anteriores y nuevos, y el motivo. Los períodos y registros cerrados
conservan su snapshot.

## Ciclo comercial implementado (feature 022)

- **Capacidad contratada reutilizable**: 15 colaboradores incluidos como capacidad del plan; `additional_capacity` se contrata explícitamente y puede reutilizarse al reemplazar personas. No se crean 15 plazas individuales.
- **Ciclo por aniversario** (`contract_anniversary`): período mensual desde la fecha efectiva de inicio del contrato, con ajuste de fin de mes/febrero/bisiestos y recuperación del día original; `day_1` queda como alternativa configurable.
- **Altas**: período completo en el período de activación, sin prorrateo; exigen autorización expresa si falta capacidad y control transaccional contra sobreasignación. Bajas y reducciones se reflejan en el período siguiente; reemplazos no generan nuevo cargo.
- **Prueba**: 30 días exactos, sin conversión ni cobro automático; datos conservados.
- **Anual**: 12 meses anticipados con 10% de descuento sobre mínimo y adicionales; complemento por meses restantes incluyendo el mes de activación; sin prorrateo.
- **Cancelación**: solicitud programada al fin del período, retiro posible, acceso conservado; renovación solo expresa.
- **Mora**: parámetros `pending` por defecto (10/30 días); no se aplica suspensión ni intereses hasta reglas aprobadas.
- **Pagos/conciliación**: registro manual idempotente, referencia única no revertida, conciliación, reversión y ajustes inmutables.
- **Comprobantes internos**: `is_internal=true`, `fiscal_document_status=not_applicable_internal`; IVA 10% solo como parámetro ilustrativo `pending` hasta validación contable.

## Fuera de alcance / pendiente de aprobación

SIFEN, RUC, timbrado, alícuota definitiva de IVA, pasarelas de pago automáticas,
retención/eliminación D-11 y cláusulas definitivas de mora, cancelación y
devoluciones requieren aprobación del propietario, abogado y contador.
