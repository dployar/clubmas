# Data Model: Commercial Billing Lifecycle

Modelo implementado en feature 022. Importes enteros `int64` en PYG; almacenamiento en UTC y cálculos de negocio en `America/Asuncion`. Las tablas existentes se amplían mediante migración versionada.

## Entity: BillingRuleSetting (`billing_rule_settings`)

Configuración versionada y tipada de reglas. Sin JSONB arbitrario.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingRuleSetting.id` | bigserial | PK | Identificador |
| `BillingRuleSetting.rule_key` | varchar(80) | NOT NULL | Clave de regla |
| `BillingRuleSetting.status` | varchar(16) | NOT NULL, IN (`approved`,`pending`) | Solo `approved` habilita efecto real |
| `BillingRuleSetting.integer_value` | bigint | NULL | Valor entero tipado |
| `BillingRuleSetting.text_value` | varchar(120) | NULL | Valor textual tipado |
| `BillingRuleSetting.boolean_value` | boolean | NULL | Valor booleano tipado |
| `BillingRuleSetting.approved_by` | varchar(120) | NULL | Responsable de aprobación |
| `BillingRuleSetting.approved_at` | timestamptz | NULL | Fecha de aprobación |
| `BillingRuleSetting.source_ref` | varchar(255) | NULL | Referencia a decisión |
| `BillingRuleSetting.effective_from` | timestamptz | NOT NULL | Inicio de vigencia |
| `BillingRuleSetting.effective_until` | timestamptz | NULL | Fin de vigencia |
| `BillingRuleSetting.created_at` | timestamptz | NOT NULL | Auditoría |
| `BillingRuleSetting.updated_at` | timestamptz | NOT NULL | Auditoría |

**Unique**: `(rule_key, effective_from)`. **Validación por clave** en `services/billing/rules.go`: `billing_anchor` (`day_1|contract_anniversary`), `additional_charge_mode` (`activation_period|next_cutoff`), `replacement_charge_mode` (`reuse_paid_capacity|charge_new`), `annual_additional_charge_mode` (`remaining_months_including_activation|next_year`), `tax_rate_percent` (0–100), `overdue_notice_days` (>0), `overdue_suspend_days` (>= notice). Defaults `pending` para IVA y mora; defaults de diseño aprobados para los modos comerciales.

## Entity: Subscription (`subscriptions`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `Subscription.billing_anchor` | varchar(24) | NOT NULL DEFAULT `contract_anniversary`, IN (`day_1`,`contract_anniversary`) | Anclaje del ciclo |
| `Subscription.contract_started_on` | timestamptz | NULL | Inicio del contrato/período |
| `Subscription.contract_ends_on` | timestamptz | NULL | Fin del período contratado vigente |
| `Subscription.additional_capacity` | integer | NOT NULL DEFAULT 0, >= 0 | Capacidad adicional contratada |
| `Subscription.scheduled_additional_capacity` | integer | NULL, >= 0 | Capacidad adicional objetivo para reducción/ampliación programada |
| `Subscription.scheduled_capacity_effective_on` | timestamptz | NULL | Fecha efectiva del cambio programado |
| `Subscription.cancellation_requested_at` | timestamptz | NULL | Solicitud de cancelación |
| `Subscription.cancellation_effective_on` | timestamptz | NULL | Fecha efectiva al fin del período |
| `Subscription.renewal_mode` | varchar(24) | NOT NULL DEFAULT `express_only`, IN (`express_only`,`express_renewal`) | Sin renovación automática silenciosa |
| `Subscription.trial_consumed` | boolean | NOT NULL DEFAULT false | Prueba no reutilizable |

La capacidad incluida (15) proviene de `Terms.IncludedMembers`/snapshot del plan; la capacidad total es `incluida + additional_capacity`. `additional_capacity` es reutilizable: no se crean 15 plazas individuales. Se conservan los campos existentes (`status`, `trial_*`, `billing_interval`, `cutoff_day`, `terms_snapshot`, `protected_until`, `annual_prepaid_at`).

## Entity: CapacityChange (`capacity_changes`)

Historial de ampliaciones, reducciones programadas, reemplazos y asignaciones de capacidad.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `CapacityChange.id` | bigserial | PK | Identificador |
| `CapacityChange.subscription_id` | bigint | NOT NULL FK → `subscriptions.id` | Suscripción |
| `CapacityChange.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant |
| `CapacityChange.event_type` | varchar(32) | NOT NULL, IN (`expansion`,`reduction_scheduled`,`reduction_applied`,`replacement`,`assignment`) | Tipo de evento |
| `CapacityChange.delta` | integer | NOT NULL | Cambio neto de capacidad adicional |
| `CapacityChange.capacity_after` | integer | NOT NULL, >= 0 | Capacidad adicional resultante |
| `CapacityChange.effective_on` | timestamptz | NOT NULL | Fecha efectiva |
| `CapacityChange.applied_at` | timestamptz | NULL | Aplicación |
| `CapacityChange.authorized_by` | bigint | NULL FK → `users.id` | Autorizante |
| `CapacityChange.reason` | varchar(255) | NULL | Motivo |
| `CapacityChange.billing_record_id` | bigint | NULL FK → `billing_records.id` | Complemento/anexo asociado |
| `CapacityChange.idempotency_key` | varchar(100) | NULL, UNIQUE cuando no NULL | Idempotencia |
| `CapacityChange.created_at` | timestamptz | NOT NULL | Auditoría |

**Restricciones**: ampliaciones/reducciones con autorización explícita; sobreasignación prevenida con bloqueo `LockForUpdate` sobre la suscripción y conteo de membresías activas; índice `(organization_id, created_at)`, `(subscription_id, event_type)`.

## Entity: BillingPeriod (`billing_periods`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingPeriod.period_kind` | varchar(24) | NOT NULL DEFAULT `monthly`, IN (`monthly`,`annual`,`annual_complement`,`adjustment`) | Tipo |
| `BillingPeriod.period_number` | integer | NOT NULL DEFAULT 1, >= 1 | Secuencia dentro del contrato |
| `BillingPeriod.rule_snapshot` | jsonb | NULL | Snapshot de reglas |
| `BillingPeriod.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |

**Restricciones**: `starts_on <= ends_on`; `starts_on` único por suscripción (ya existente); trigger PostgreSQL `billing_periods_no_overlap` impide períodos solapados por `subscription_id`; período `closed` no se reabre. Intervalos semianuales/mensuales por aniversario con fecha de fin inclusiva.

## Entity: BillingRecord (`billing_records`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingRecord.net_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Neto |
| `BillingRecord.tax_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | IVA |
| `BillingRecord.total_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Neto + IVA |
| `BillingRecord.currency` | varchar(8) | NOT NULL DEFAULT `PYG`, IN (`PYG`) | Moneda |
| `BillingRecord.discount_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | Descuento anual |
| `BillingRecord.rule_snapshot` | jsonb | NULL | Reglas aplicadas |
| `BillingRecord.record_kind` | varchar(24) | NOT NULL DEFAULT `regular`, IN (`regular`,`annual_complement`,`adjustment`) | Tipo de comprobante interno |
| `BillingRecord.source_record_id` | bigint | NULL FK → `billing_records.id` | Origen de complemento/ajuste |
| `BillingRecord.fiscal_document_status` | varchar(32) | NOT NULL DEFAULT `not_applicable_internal`, IN (`not_applicable_internal`,`pending_sifen`,`issued`) | Estado fiscal |
| `BillingRecord.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |
| `BillingRecord.due_on` | timestamptz | NULL | Vencimiento del comprobante interno |

**Restricciones**: `total_amount = net_amount + tax_amount`; `amount` heredado igual a `total_amount`; `is_internal=true` mientras `fiscal_document_status='not_applicable_internal'`; un solo registro `regular` por período (índice único parcial); registros emitidos no se editan; trigger bloquea modificación de importes/líneas de registros `issued` salvo transición desde `pending_review`.

## Entity: Payment (`payments`) — ampliación

| Campo nuevo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `Payment.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |
| `Payment.status` | varchar(16) | NOT NULL DEFAULT `registered`, IN (`registered`,`reconciled`,`reversed`) | Estado |
| `Payment.reconciled_by` | bigint | NULL FK → `users.id` | Conciliador |
| `Payment.reconciled_at` | timestamptz | NULL | Fecha |
| `Payment.reversed_at` | timestamptz | NULL | Fecha reversión |
| `Payment.reversal_reason` | varchar(255) | NULL | Motivo |

**Restricciones**: `amount > 0`; pagos reversados no suman al total pagado; pago conciliado no se edita; unicidad de `(billing_record_id, reference)` para transferencias no reversadas (duplicados rechazados); trigger bloquea DELETE.

## Entity: BillingAdjustment (`billing_adjustments`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingAdjustment.id` | bigserial | PK | Identificador |
| `BillingAdjustment.billing_record_id` | bigint | NOT NULL FK → `billing_records.id` | Registro afectado |
| `BillingAdjustment.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant derivado |
| `BillingAdjustment.kind` | varchar(16) | NOT NULL, IN (`credit`,`debit`,`correction`) | Tipo |
| `BillingAdjustment.net_amount` | bigint | NOT NULL, >= 0 | Neto |
| `BillingAdjustment.tax_amount` | bigint | NOT NULL DEFAULT 0, >= 0 | IVA |
| `BillingAdjustment.total_amount` | bigint | NOT NULL, >= 0 | Total |
| `BillingAdjustment.reason` | varchar(255) | NOT NULL | Motivo |
| `BillingAdjustment.approved_by` | bigint | NOT NULL FK → `users.id` | Aprobador |
| `BillingAdjustment.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |
| `BillingAdjustment.created_at` | timestamptz | NOT NULL | Auditoría |

**Restricciones**: `total_amount = net_amount + tax_amount`; inmutable (trigger bloquea UPDATE/DELETE).

## Entity: SubscriptionLifecycleEvent (`subscription_lifecycle_events`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `SubscriptionLifecycleEvent.id` | bigserial | PK | Identificador |
| `SubscriptionLifecycleEvent.subscription_id` | bigint | NOT NULL FK → `subscriptions.id` | Suscripción |
| `SubscriptionLifecycleEvent.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant |
| `SubscriptionLifecycleEvent.event_type` | varchar(48) | NOT NULL | Evento del ciclo |
| `SubscriptionLifecycleEvent.occurred_at` | timestamptz | NOT NULL | Instante UTC |
| `SubscriptionLifecycleEvent.effective_on` | timestamptz | NULL | Fecha efectiva |
| `SubscriptionLifecycleEvent.actor_user_id` | bigint | NULL FK → `users.id` | Actor |
| `SubscriptionLifecycleEvent.reason` | varchar(255) | NULL | Motivo |
| `SubscriptionLifecycleEvent.metadata` | jsonb | NULL | Datos acotados |
| `SubscriptionLifecycleEvent.idempotency_key` | varchar(80) | NULL, UNIQUE cuando no NULL | Idempotencia |

**Reglas**: append-only (trigger bloquea UPDATE/DELETE); estados contractual/financiero/acceso se derivan de atributos y eventos.

## Entity: BillingExport (`billing_exports`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `BillingExport.id` | bigserial | PK | Identificador |
| `BillingExport.requested_by` | bigint | NOT NULL FK → `users.id` | Administrador |
| `BillingExport.organization_id` | bigint | NOT NULL FK → `organizations.id` | Tenant |
| `BillingExport.filters` | jsonb | NOT NULL | Filtros |
| `BillingExport.sha256` | char(64) | NOT NULL, hex minúsculas | Checksum |
| `BillingExport.row_count` | integer | NOT NULL, >= 0 | Filas |
| `BillingExport.download_token_hash` | char(64) | NOT NULL | Hash del token |
| `BillingExport.expires_at` | timestamptz | NOT NULL | Vigencia |
| `BillingExport.downloaded_at` | timestamptz | NULL | Consumo único |
| `BillingExport.created_at` | timestamptz | NOT NULL | Auditoría |

**Reglas**: token de un solo uso, hash en base, descarga por mismo administrador, aislamiento por tenant, comprobante interno no fiscal marcado.


### Cotización de capacidad

`subscription_lifecycle_events` registra `capacity_quoted` con un identificador
opaco único, el actor, organización, suscripción, instante y vencimiento.
`metadata.terms` conserva los importes enteros PYG, plan, capacidad, período y
evidencia contractual usada en el cálculo. La confirmación utiliza una clave
distinta derivada del identificador y vinculada a `capacity_changes`. Una
cotización sola no reserva plazas ni genera un cargo. Un cierre mensual que
difiere de las condiciones confirmadas queda pendiente de revisión.
