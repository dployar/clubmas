# Data Model: Piloto corporativo en Paraguay

## Entidades existentes que cambian

### Subscription (`subscriptions`)

| Campo | Tipo | Regla |
|-------|------|-------|
| `accepted_price_per_member` | bigint, nullable | Tarifa acordada al aceptar; ≥ 1 para aceptaciones registradas a partir del piloto. Null en aceptaciones previas = pendiente de revisión. |
| `billing_starts_on` | date, nullable | Primer día del primer período pago; obligatorio para aceptaciones nuevas. Null en aceptaciones previas = pendiente de revisión, sin cobro. |

Se conservan `status`, `trial_started_at`, `trial_ends_at`, `commercial_acceptance_at`,
`accepted_by`, `cutoff_day` y la restricción `UNIQUE(organization_id)`.

**Transiciones**: las actuales (`pending → trialing`, `trialing → active|suspended|cancelled`,
`active ↔ suspended`, `* → cancelled`). El vencimiento es derivado (`expired`) y no se persiste.
La aceptación tardía ocurre desde `trialing` (aunque el estado efectivo sea `expired`).

### BillingPeriod (`billing_periods`)

| Campo | Tipo | Regla |
|-------|------|-------|
| `status` | string | Valores: `open`, `pending_review`, `closed`. |

Se conserva `UNIQUE(subscription_id, starts_on)` y `closed_at`.

**Transiciones**: `open → closed` (cierre normal) o `open → pending_review → closed` (cierre
atrasado que requiere confirmación manual).

### BillingRecord (`billing_records`)

| Campo | Tipo | Regla |
|-------|------|-------|
| `line_items` | json, nullable | Líneas por programa: `benefit_program_id` (nullable solo en líneas legacy), `kind`, `billable_members`, `price_per_member`, `subtotal`. |
| `status` | string, default `issued` | `issued` o `pending_review`. |
| `confirmed_by` | foreign id, nullable | Usuario que confirma un cierre pendiente. |
| `confirmed_at` | timestamp, nullable | Momento de la confirmación. |
| `review_note` | string, nullable | Motivo o detalle de la reconstrucción manual. |

Se conservan `billing_period_id`, `billable_members`, `price_per_member`, `amount`,
`is_internal` y timestamps.

**Restricciones**:
- `UNIQUE(billing_period_id)` para idempotencia.
- Cuando `status = issued`: `amount = SUM(line_items[].subtotal)` y
  `billable_members = SUM(line_items[].billable_members)`.

**Transiciones**: `pending_review → issued` (solo por confirmación manual del administrador);
`issued` es inmutable.

### Payment (`payments`)

| Campo | Tipo | Regla |
|-------|------|-------|
| `reference` | string(255), nullable | Referencia de la transferencia. |

Se conservan `billing_record_id`, `amount` (> 0), `paid_on`, `method` (`transfer`, `cash`,
`other`), `receipt_path`, `registered_by`.

**Estado de pago (derivado, no persistido)**:
- `pending`: sin pagos.
- `partial`: `0 < SUM(amount) < billing_record.amount`.
- `paid`: `SUM(amount) ≥ billing_record.amount`.

### OrganizationMembership

Sin campos nuevos. Se usan `status`, `activated_at`, `suspended_at` y `deactivated_at` para
reconstruir el padrón al corte; si no alcanzan, el cierre queda `pending_review`.

## Entidades sin persistencia nueva

### Acceso del beneficiario

Resultado de recorrer las membresías activas del usuario por email y comprobar la suscripción
de cada institución:

```text
enabled(membership) = subscription.IsEnabled(now)
access = any(enabled(membership) for membership in active_memberships(user))
issuable_membership = first(enabled membership ordered by id)
```

### Estado comercial del período

```text
amount_total = SUM(line.subtotal)
line.subtotal = line.billable_members * line.price_per_member
line.price_per_member = PricePerMember(organization, program.kind, cutoff)
```

`PricePerMember` prioriza: empresa + programa > empresa general > programa global > tarifa
inicial.

## Relaciones

```text
Organization 1─1 Subscription 1─N BillingPeriod 1─0..1 BillingRecord 1─N Payment
Organization 1─N BenefitProgram 1─N OrganizationMembership
OrganizationMembership 1─N Coupon
User 1─N Payment (registered_by)
User 0..1 Subscription (accepted_by)
```

## Reglas de validación

- Una aceptación registrada a partir del piloto no puede guardarse sin tarifa acordada ni fecha de inicio del primer período pago; una aceptación previa con ambos campos nulos queda en revisión y no genera cobro.
- Los registros de facturación existentes se migran con `status='issued'` y una línea legacy con `benefit_program_id` nulo, de modo que `amount` sigue siendo igual a la suma de subtotales.
- Un período no puede facturarse antes de `subscription.billing_starts_on`.
- Un registro `issued` no puede modificarse; solo se agregan pagos.
- Un pago debe tener importe positivo, fecha válida y método permitido.
- Un cierre no puede crear dos registros para el mismo período.
- Una confirmación manual exige importe ≥ 0 y nota; deja autor y fecha.
- El bloqueo de acceso de una institución no afecta membresías de otra.
