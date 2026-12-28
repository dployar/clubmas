# Data Model: Commercial Billing Lifecycle

Modelo objetivo **no implementado**. Todos los importes son enteros `int64` en PYG (`currency = 'PYG'`), fechas en UTC para persistencia y cálculos de negocio en `America/Asuncion`. Las tablas existentes (`subscriptions`, `pricing_plans`, `billing_periods`, `billing_records`, `payments`) se amplían de forma versionada; las reglas propuestas no se activan hasta aprobación.

## Entity: BillingRuleSetting (`billing_rule_settings`)

Configuración versionada de reglas comerciales. Una regla `pending` no tiene efecto operativo.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingRuleSetting.id` | bigserial | PK | Identificador |
| `BillingRuleSetting.rule_key` | varchar(80) | NOT NULL | Clave de regla (`billing_anchor`, `additional_charge_mode`, `replacement_charge_mode`, `annual_complement_mode`, `cancellation_notice_days`, `overdue_notice_days`, `overdue_suspend_days`, `tax_rate_percent`, etc.) |
| `BillingRuleSetting.status` | varchar(16) | NOT NULL, IN (`approved`,`pending`) | Estado de aprobación; solo `approved` habilita comportamiento definitivo |
| `BillingRuleSetting.value` | jsonb | NOT NULL | Valor tipado según la regla; para `pending` queda inerte |
| `BillingRuleSetting.approved_by` | varchar(120) | NULL | Responsable de aprobación (propietario/abogado/contador) |
| `BillingRuleSetting.approved_at` | timestamptz | NULL | Fecha de aprobación |
| `BillingRuleSetting.source_ref` | varchar(255) | NULL | Referencia a decisión/matriz |
| `BillingRuleSetting.effective_from` | timestamptz | NOT NULL | Inicio de vigencia |
| `BillingRuleSetting.effective_until` | timestamptz | NULL | Fin de vigencia |
| `BillingRuleSetting.created_at` | timestamptz | NOT NULL | Auditoría |

**Unique**: `(rule_key, effective_from)`. **Reglas**: no dos versiones vigentes de la misma clave; una regla `pending` no puede ser usada por cierres definitivos; cambios crean nueva versión y no editan históricos.

## Entity: ContractedSlot (`contracted_slots`)

Plaza contratada reutilizable (propuesta de diseño pendiente de aprobación). Se crea al contratar o ampliar; puede quedar libre o asignada sin crear una nueva plaza en un reemplazo.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `ContractedSlot.id` | bigserial | PK | Identificador |
| `ContractedSlot.subscription_id` | bigint | NOT NULL FK → `subscriptions.id` | Contrato/suscripción |
| `ContractedSlot.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant empresa; coincide con la suscripción |
| `ContractedSlot.slot_code` | varchar(40) | NOT NULL | Código estable dentro de la suscripción |
| `ContractedSlot.status` | varchar(16) | NOT NULL, IN (`active`,`released`) | Vigencia comercial de la plaza |
| `ContractedSlot.opened_on` | timestamptz | NOT NULL | Alta de la plaza |
| `ContractedSlot.closed_on` | timestamptz | NULL | Cierre definitivo; NULL si activa |
| `ContractedSlot.source` | varchar(32) | NOT NULL, IN (`included`,`additional`,`replacement`,`migration`) | Origen de la plaza |
| `ContractedSlot.created_at` | timestamptz | NOT NULL | Auditoría |
| `ContractedSlot.updated_at` | timestamptz | NOT NULL | Auditoría |

**Unique**: `(subscription_id, slot_code)`. **Índice**: `(organization_id, status)`, `(subscription_id, opened_on)`. **Regla**: `closed_on` debe ser posterior a `opened_on`; una plaza `released` no admite nuevas asignaciones; no se elimina físicamente una plaza con historial.

## Entity: SlotAssignment (`slot_assignments`)

Asignación efectiva de una persona (membresía) a una plaza. Los altas/bajas/reemplazos se registran aquí y se reflejan en el período según la regla aprobada.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `SlotAssignment.id` | bigserial | PK | Identificador |
| `SlotAssignment.slot_id` | bigint | NOT NULL FK → `contracted_slots.id` | Plaza ocupada |
| `SlotAssignment.membership_id` | bigint | NOT NULL FK → `organization_memberships.id` | Colaborador/membresía asignada |
| `SlotAssignment.assigned_from` | timestamptz | NOT NULL | Inicio efectivo |
| `SlotAssignment.assigned_to` | timestamptz | NULL | Fin efectivo; NULL si vigente |
| `SlotAssignment.reason` | varchar(32) | NOT NULL, IN (`new`,`replacement`,`reactivation`,`transfer`,`migration`) | Motivo verificable |
| `SlotAssignment.replaced_assignment_id` | bigint | NULL FK → `slot_assignments.id` | Asignación anterior reemplazada cuando corresponda |
| `SlotAssignment.created_by` | bigint | NULL FK → `users.id` | Actor que registra |
| `SlotAssignment.created_at` | timestamptz | NOT NULL | Auditoría |
| `SlotAssignment.updated_at` | timestamptz | NOT NULL | Auditoría |

**Restricciones**: `assigned_to IS NULL OR assigned_to > assigned_from`; una sola asignación vigente por plaza y una sola asignación vigente por membresía (índices únicos parciales `WHERE assigned_to IS NULL`); no se solapan asignaciones de la misma plaza/membresía (validación transaccional + índices); una baja cierra `assigned_to` sin borrar la fila. **Índice**: `(slot_id, assigned_from)`, `(membership_id, assigned_from)`.

## Entity: Subscription (`subscriptions`) — ampliación

Se conservan los campos actuales (`status`, `trial_started_at`, `trial_ends_at`, `commercial_acceptance_at`, `accepted_by`, `accepted_price_per_member`, `billing_starts_on`, `billing_interval`, `protected_until`, `terms_snapshot`, `annual_prepaid_at`, `cutoff_day`).

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `Subscription.billing_anchor` | varchar(16) | NOT NULL DEFAULT `day_1`, IN (`day_1`,`anniversary`) | Anclaje del ciclo; `anniversary` es propuesta pendiente y no se usa hasta aprobación |
| `Subscription.contract_started_on` | timestamptz | NULL | Inicio del contrato anual/mensual aceptado |
| `Subscription.contract_ends_on` | timestamptz | NULL | Fin del período contratado vigente |
| `Subscription.cancellation_requested_at` | timestamptz | NULL | Fecha de solicitud de cancelación |
| `Subscription.cancellation_effective_on` | timestamptz | NULL | Fecha efectiva al final del período |
| `Subscription.renewal_mode` | varchar(16) | NOT NULL DEFAULT `manual`, IN (`manual`,`express_renewal`) | Sin renovación automática; `express_renewal` exige nueva aceptación expresa |
| `Subscription.trial_consumed` | boolean | NOT NULL DEFAULT false | La prueba no se extiende ni se repite automáticamente |

**Reglas**: la prueba dura exactamente 30 días (`trial_ends_at = trial_started_at + 30 days`); al vencer sin `commercial_acceptance_at`, acceso suspendido sin crear cargo; `cancellation_effective_on` no puede ser anterior a hoy si hay período pagado vigente; una cancelación solicitada no cambia acceso antes de la fecha efectiva. `billing_anchor = anniversary` permanece inerte si la regla `billing_anchor` está `pending`.

## Entity: BillingPeriod (`billing_periods`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingPeriod.period_kind` | varchar(24) | NOT NULL DEFAULT `monthly`, IN (`monthly`,`annual`,`annual_complement`,`adjustment`) | Tipo de período/registro |
| `BillingPeriod.period_number` | integer | NOT NULL DEFAULT 1, >= 1 | Secuencia dentro del contrato |
| `BillingPeriod.rule_snapshot` | jsonb | NULL | Reglas aplicadas y su estado/versionado |
| `BillingPeriod.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia de apertura/cierre |

**Restricciones**: `starts_on < ends_on`; un período `closed` no se reabre; rango no solapado por suscripción (índice único parcial/exclusion validado en transacción); `period_kind=annual_complement` debe referenciar una suscripción anual activa o su período anual pagado.

## Entity: BillingRecord (`billing_records`) — ampliación

Se conservan `billing_period_id`, `billable_members`, `price_per_member`, `amount`, `line_items`, `terms_snapshot`, `status`, `confirmed_by`, `confirmed_at`, `review_note`, `is_internal`.

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingRecord.net_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Subtotal neto antes de IVA |
| `BillingRecord.tax_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | IVA en PYG (alícuota configurada; 0 si no aprobada) |
| `BillingRecord.total_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Total a pagar = neto + IVA |
| `BillingRecord.currency` | varchar(8) | NOT NULL DEFAULT `PYG`, IN (`PYG`) | Moneda |
| `BillingRecord.discount_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Descuento aplicado (anual u otro aprobado) |
| `BillingRecord.rule_snapshot` | jsonb | NULL | Snapshot de reglas/parámetros aplicados |
| `BillingRecord.record_kind` | varchar(24) | NOT NULL DEFAULT `regular`, IN (`regular`,`annual_complement`,`adjustment`) | Tipo de comprobante interno |
| `BillingRecord.source_record_id` | bigint | NULL FK → `billing_records.id` | Registro origen de complemento/ajuste |
| `BillingRecord.fiscal_document_status` | varchar(32) | NOT NULL DEFAULT `not_applicable_internal`, IN (`not_applicable_internal`,`pending_sifen`,`issued`) | Estado fiscal; solo `not_applicable_internal` mientras SIFEN no esté validado |
| `BillingRecord.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia de emisión |

**Restricciones**: `total_amount = net_amount + tax_amount`; `amount` existente se conserva igual a `total_amount` para compatibilidad; registro `issued` inmutable (sin UPDATE de importes/líneas); `is_internal=true` obligatorio mientras `fiscal_document_status='not_applicable_internal'`; un solo registro regular no anulado por período (índice único parcial); complemento no duplica mínimo del contrato anual. **Índice**: `(billing_period_id, record_kind)`, `(source_record_id)`.

## Entity: Payment (`payments`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `Payment.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Evita doble registro de pago |
| `Payment.status` | varchar(16) | NOT NULL DEFAULT `registered`, IN (`registered`,`reconciled`,`reversed`) | Estado de conciliación |
| `Payment.reconciled_by` | bigint | NULL FK → `users.id` | Actor que concilia |
| `Payment.reconciled_at` | timestamptz | NULL | Fecha de conciliación |
| `Payment.reversed_at` | timestamptz | NULL | Fecha de reversión |
| `Payment.reversal_reason` | varchar(255) | NULL | Motivo de reversión |

**Restricciones**: `amount > 0`; no se elimina un pago; reversión crea estado trazable; un pago conciliado no se modifica. **Índice**: `(billing_record_id, status)`, `(idempotency_key)` único parcial.

## Entity: BillingAdjustment (`billing_adjustments`)

Ajuste nuevo e inmutable por diferencia de conciliación o corrección aprobada; nunca modifica un registro cerrado.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingAdjustment.id` | bigserial | PK | Identificador |
| `BillingAdjustment.billing_record_id` | bigint | NOT NULL FK → `billing_records.id` | Registro afectado |
| `BillingAdjustment.kind` | varchar(16) | NOT NULL, IN (`credit`,`debit`,`correction`) | Tipo |
| `BillingAdjustment.net_amount` | bigint | NOT NULL, >= 0 | Neto del ajuste |
| `BillingAdjustment.tax_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | IVA del ajuste |
| `BillingAdjustment.total_amount` | bigint | NOT NULL, >= 0 | Total del ajuste |
| `BillingAdjustment.reason` | varchar(255) | NOT NULL | Motivo |
| `BillingAdjustment.approved_by` | bigint | NOT NULL FK → `users.id` | Aprobador |
| `BillingAdjustment.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |
| `BillingAdjustment.created_at` | timestamptz | NOT NULL | Auditoría |

**Restricciones**: `total_amount = net_amount + tax_amount`; inmutable una vez creado; solo admin autorizado; auditado.

## Entity: SubscriptionLifecycleEvent (`subscription_lifecycle_events`)

Historial append-only de eventos del ciclo de suscripción; complementa `audit_logs`.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `SubscriptionLifecycleEvent.id` | bigserial | PK | Identificador |
| `SubscriptionLifecycleEvent.subscription_id` | bigint | NOT NULL FK → `subscriptions.id` | Suscripción |
| `SubscriptionLifecycleEvent.event_type` | varchar(48) | NOT NULL | `trial_started`, `trial_expired`, `accepted`, `period_opened`, `period_closed`, `cancel_requested`, `cancellation_scheduled`, `cancelled`, `overdue`, `suspended`, `reactivated`, `payment_reconciled`, `adjustment_created` |
| `SubscriptionLifecycleEvent.occurred_at` | timestamptz | NOT NULL | Instante UTC |
| `SubscriptionLifecycleEvent.effective_on` | timestamptz | NULL | Fecha efectiva cuando difiere del evento |
| `SubscriptionLifecycleEvent.actor_user_id` | bigint | NULL FK → `users.id` | Actor o NULL si sistema |
| `SubscriptionLifecycleEvent.reason` | varchar(255) | NULL | Motivo/nota sin PII innecesaria |
| `SubscriptionLifecycleEvent.metadata` | jsonb | NULL | Datos acotados de transición |
| `SubscriptionLifecycleEvent.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |

**Reglas**: solo INSERT/SELECT desde la aplicación; sin UPDATE/DELETE; los estados se derivan de eventos/atributos sin perder historial.

## Entity: BillingExport (`billing_exports`)

Exportación contable autorizada y verificable.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingExport.id` | bigserial | PK | Identificador |
| `BillingExport.requested_by` | bigint | NOT NULL FK → `users.id` | Administrador autorizado |
| `BillingExport.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant obligatorio |
| `BillingExport.filters` | jsonb | NOT NULL | Rango, tipos y estado fiscal |
| `BillingExport.sha256` | char(64) | NOT NULL, hex minúsculas | Checksum del archivo |
| `BillingExport.row_count` | integer | NOT NULL, >= 0 | Filas exportadas |
| `BillingExport.download_token_hash` | char(64) | NOT NULL | Hash SHA-256 del token de un solo uso |
| `BillingExport.expires_at` | timestamptz | NOT NULL | Vigencia del token |
| `BillingExport.downloaded_at` | timestamptz | NULL | Consumo único |
| `BillingExport.created_at` | timestamptz | NOT NULL | Auditoría |

**Reglas**: generación por POST auditada; descarga por token de un solo uso, mismo administrador; aislamiento por tenant; incluye marca de comprobante interno no fiscal.
