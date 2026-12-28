# Tasks: Commercial Billing Lifecycle

**Input**: Design documents from `specs/022-commercial-billing-lifecycle/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/billing-lifecycle.md
**Estado**: implementación en revisión tras integrar representación contractual. Los checks anteriores corresponden a un HEAD previo.

**Formato**: `[ID] [P?] [Story] Descripción (ruta exacta)`

---

## Phase 1: Setup (Shared Infrastructure)

- [x] T001 Confirmar worktree `.worktrees/022-commercial-billing-lifecycle` y merge de `main` (`ce35947`, PR #16) con conflicto `.specify/feature.json` resuelto preservando feature 022
- [x] T002 Inventariar `services/billing`, `models/`, `handlers/admin/` y tests existentes; mantener precios aprobados y stack sin dependencias nuevas

---

## Phase 2: Foundational (Blocking Prerequisites)

- [x] T003 Crear `billing_rule_settings` tipada en `database/migrations/2026_12_28_000000_extend_commercial_billing_lifecycle.go` con `BillingRuleSetting.rule_key`, `BillingRuleSetting.status`, `BillingRuleSetting.integer_value`, `BillingRuleSetting.text_value`, `BillingRuleSetting.boolean_value`, `BillingRuleSetting.approved_by`, `BillingRuleSetting.approved_at`, `BillingRuleSetting.source_ref`, `BillingRuleSetting.effective_from`, `BillingRuleSetting.effective_until`, `BillingRuleSetting.created_at`, `BillingRuleSetting.updated_at` de `data-model.md`; se reemplazó JSONB arbitrario por columnas tipadas
- [x] T004 Ampliar `subscriptions` en la misma migración con `Subscription.billing_anchor`, `Subscription.contract_started_on`, `Subscription.contract_ends_on`, `Subscription.additional_capacity`, `Subscription.scheduled_additional_capacity`, `Subscription.scheduled_capacity_effective_on`, `Subscription.cancellation_requested_at`, `Subscription.cancellation_effective_on`, `Subscription.renewal_mode`, `Subscription.trial_consumed` de `data-model.md`; capacidad incluida es del plan, sin 15 registros individuales
- [x] T005 Crear `capacity_changes` en la misma migración con `CapacityChange.subscription_id`, `CapacityChange.organization_id`, `CapacityChange.event_type`, `CapacityChange.delta`, `CapacityChange.capacity_after`, `CapacityChange.effective_on`, `CapacityChange.applied_at`, `CapacityChange.authorized_by`, `CapacityChange.reason`, `CapacityChange.billing_record_id`, `CapacityChange.idempotency_key`, `CapacityChange.created_at` de `data-model.md`
- [x] T006 Ampliar `billing_periods` y `billing_records` con `BillingPeriod.period_kind`, `BillingPeriod.period_number`, `BillingPeriod.rule_snapshot`, `BillingPeriod.idempotency_key` y `BillingRecord.net_amount`, `BillingRecord.tax_amount`, `BillingRecord.total_amount`, `BillingRecord.currency`, `BillingRecord.discount_amount`, `BillingRecord.rule_snapshot`, `BillingRecord.record_kind`, `BillingRecord.source_record_id`, `BillingRecord.fiscal_document_status`, `BillingRecord.idempotency_key`, `BillingRecord.due_on` de `data-model.md`
- [x] T007 Crear `subscription_lifecycle_events`, `billing_adjustments` y `billing_exports` con `SubscriptionLifecycleEvent.subscription_id`, `SubscriptionLifecycleEvent.organization_id`, `SubscriptionLifecycleEvent.event_type`, `SubscriptionLifecycleEvent.occurred_at`, `SubscriptionLifecycleEvent.effective_on`, `SubscriptionLifecycleEvent.actor_user_id`, `SubscriptionLifecycleEvent.reason`, `SubscriptionLifecycleEvent.metadata`, `SubscriptionLifecycleEvent.idempotency_key`; `BillingAdjustment.billing_record_id`, `BillingAdjustment.organization_id`, `BillingAdjustment.kind`, `BillingAdjustment.net_amount`, `BillingAdjustment.tax_amount`, `BillingAdjustment.total_amount`, `BillingAdjustment.reason`, `BillingAdjustment.approved_by`, `BillingAdjustment.idempotency_key`, `BillingAdjustment.created_at`; `BillingExport.requested_by`, `BillingExport.organization_id`, `BillingExport.filters`, `BillingExport.sha256`, `BillingExport.row_count`, `BillingExport.download_token_hash`, `BillingExport.expires_at`, `BillingExport.downloaded_at`, `BillingExport.created_at` de `data-model.md`
- [x] T008 Ampliar `payments` con `Payment.idempotency_key`, `Payment.status`, `Payment.reconciled_by`, `Payment.reconciled_at`, `Payment.reversed_at`, `Payment.reversal_reason` de `data-model.md`
- [x] T009 Implementar enforcement PostgreSQL en la migración: índices únicos parciares de idempotencia/referencia, trigger `billing_periods_no_overlap`, inmutabilidad de registros `issued`, ajustes/eventos append-only, bloqueo DELETE de pagos y CHECKs monetarios
- [x] T010 Crear modelos `models/billing_rule_setting.go`, `models/capacity_change.go`, `models/billing_adjustment.go`, `models/subscription_lifecycle_event.go`, `models/billing_export.go` y ampliar `models/subscription.go`, `models/billing_period.go`, `models/billing_record.go`, `models/payment.go`
- [x] T011 Implementar `services/billing/rules.go` con defaults aprobados de diseño, defaults `pending` para IVA/mora, `ValidateRuleSetting` y `RulesSnapshot` sin JSONB arbitrario; verificado por `TestBillingRuleValidationAndTypedDefaults`
- [x] T012 Implementar `services/billing/calendar.go` con aniversario, 29/30/31, febrero, bisiestos, América/Asunción y recuperación del día original; verificado por `TestBillingAnniversaryMonthEndLeapAndFebruary`
- [x] T013 Implementar helpers de auditoría, idempotencia y snapshots en `services/billing/` (`periods.go`, `lifecycle.go`, `capacity.go`, `reconciliation.go`, `export.go`) sin PII innecesaria
- [x] T014 Agregar pruebas de migración/restricciones en `tests/integration/billing_lifecycle_test.go` y actualizar `tests/integration/pilot_schema_test.go`

---

## Phase 3: User Story 1 — Prueba gratuita y primer período pago (Priority: P1) 🎯 MVP

### Tests for US1

- [x] T015 [P] [US1] `tests/integration/billing_lifecycle_test.go::TestBillingTrialExactly30DaysAndNoAutomaticCharge`: 30 días exactos, vencimiento sin conversión, sin cargo, no repetir prueba
- [x] T016 [P] [US1] `tests/integration/billing_lifecycle_test.go` + `tests/feature/pilot_subscription_test.go`: contratación expresa, `commercial_acceptance_at`, `contract_started_on`, `contract_ends_on`, anclaje de aniversario y sin retroactivo

### Implementation for US1

- [x] T017 [US1] Extender `services/billing/subscriptions.go`/`models/subscription.go`: prueba exacta 30 días, `trial_consumed`, vencimiento sin cargo, estados contractual/acceso
- [ ] T018 [US1] Extender `AcceptCommercial`: contratación expresa, período pago sin superposición con prueba, `ContractStartedOn`/`ContractEndsOn`, `RenewalMode=express_only`, sin prorrateo
- [x] T019 [US1] Implementar `services/billing/lifecycle.go` y eventos `trial_started`, `trial_expired`, `accepted`, `period_opened`, `cancelled` con idempotencia
- [x] T020 [US1] Implementar estados y acciones en `handlers/organization/subscription.go` y `resources/js/pages/Organization/Subscription.vue` con estados accesibles y español

---

## Phase 4: User Story 2 — Capacidad contratada, altas, bajas, reemplazos y reactivaciones (Priority: P1)

### Tests for US2

- [x] T021 [P] [US2] `tests/integration/billing_lifecycle_test.go::TestBillingCapacityReusableExpansionAndReplacement`: capacidad incluida del plan, adicional, plazas disponibles, bloqueo por sobreasignación, ampliación 15+5+1=21 y reemplazo sin nuevo cargo
- [x] T022 [P] [US2] `tests/integration/billing_lifecycle_test.go` + `tests/feature/billing_lifecycle_test.go`: ejemplo neto Gs. 210.000 con 21 activos, expansión explícita idempotente y reducción programada
- [x] T023 [P] [US2] `tests/integration/billing_lifecycle_test.go::TestBillingConcurrentExpandIdempotent`: ampliación concurrente con misma clave aplica capacidad una sola vez

### Implementation for US2

- [x] T024 [US2] Implementar `services/billing/capacity.go`: `SubscriptionCapacitySummary`, `ExpandCapacity`, `ScheduleCapacityReduction`, `ApplyScheduledCapacityChanges`, `EnsureCapacityAvailableTx` con bloqueo y `CapacityChange`
- [x] T025 [US2] Adaptar `services/billing/periods.go` y `calculator.go` para facturar capacidad contratada, reutilizable y sin prorrateo; agrupar miembros/huecos de capacidad con mínimo único
- [x] T026 [US2] Implementar control transaccional de altas en `services/memberships/service.go` y `import_commit.go`; reemplazo/reactivación sin doble cobro
- [x] T027 [US2] Cotizar en el servidor, mostrar importes, confirmar con identificador ligado al actor y validar bajo bloqueo de suscripción; probar errores de red, precio y período, y la correspondencia del importe autorizado con el cierre mensual.

---

## Phase 5: User Story 3 — Contratos anuales y complementario (Priority: P2)

### Tests for US3

- [x] T028 [P] [US3] `tests/integration/billing_lifecycle_test.go::TestBillingAnnualContractExampleAndComplement`: contrato 12 meses, descuento 10%, protección 12 meses y ejemplo 1.620.000/162.000/1.782.000 y complemento 450.000/45.000/495.000
- [x] T029 [P] [US3] `tests/integration/billing_lifecycle_test.go`: idempotencia de cierre anual, complemento vinculado a `SourceRecordID`, segunda ampliación sucesiva con meses restantes correctos y sin duplicar mínimo

### Implementation for US3

- [x] T030 [US3] Implementar `services/billing/annual.go` y `calculator.go::CalculatePeriod` con meses contractuales, descuento anual entero PYG y alícuota configurable
- [x] T031 [US3] Implementar `CreateAnnualComplementRecord` en `services/billing/annual.go`: meses restantes incluyendo activación, `RecordKind=annual_complement`, `SourceRecordID`, sin doble facturación
- [x] T032 [US3] Integrar en `services/billing/periods.go`/`capacity.go` snapshots `TermsSnapshot`, `RuleSnapshot`, `DiscountAmount`, `NetAmount`, `TaxAmount`, `TotalAmount`, `Currency=PYG`
- [x] T033 [US3] Actualizar `handlers/admin/billing.go` y `resources/js/pages/Admin/Billing/Index.vue` para mostrar neto/IVA/total/descuento/comprobante interno no fiscal

---

## Phase 6: User Story 4 — Cancelación, mora y suspensión (Priority: P2)

### Tests for US4

- [x] T034 [P] [US4] `tests/integration/billing_lifecycle_test.go::TestBillingCancellationWithdrawalAndExpressRenewal` y `tests/feature/billing_lifecycle_test.go`: cancelación programada conserva acceso, retiro, efectividad al fin del período, renovación solo expresa
- [x] T035 [P] [US4] `tests/integration/billing_lifecycle_test.go::TestBillingOverdueRulesPendingVsApproved`: regla pendiente inerte; regla aprobada en fixture registra aviso/suspensión sin intereses ni ajustes automáticos

### Implementation for US4

- [x] T036 [US4] Implementar `RequestCancellation`, `WithdrawCancellation`, `ApplyDueLifecycleEvents`, `RenewSubscription` en `services/billing/lifecycle.go` con `CancellationRequestedAt`, `CancellationEffectiveOn`, `RenewalMode`, `ContractEndsOn`
- [x] T037 [US4] Implementar rutas/acciones `handlers/organization/billing_lifecycle.go` y UI de cancelación en `Subscription.vue`
- [x] T038 [US4] Implementar `EvaluateOverdue` parametrizado por `BillingRuleSetting` (`pending` por defecto) y eventos `overdue`/`suspended`/`reactivated`

---

## Phase 7: User Story 5 — Facturación, conciliación y exportación contable (Priority: P2)

### Tests for US5

- [x] T039 [P] [US5] `tests/integration/billing_lifecycle_test.go::TestBillingRuleValidationAndTypedDefaults` y `tests/unit/billing_*`: aritmética exacta PYG, mínimo, descuento truncado, IVA configurable/ilustrativo
- [x] T040 [P] [US5] `tests/integration/billing_lifecycle_test.go::TestBillingConcurrentExpandIdempotent` y cierres idempotentes: concurrencia/idempotencia sin duplicar cargos
- [x] T041 [P] [US5] `tests/integration/billing_lifecycle_test.go::TestBillingPaymentsReconciliationReversalAndAdjustments`: pagos duplicados, parciales, conciliación, reversión, ajuste idempotente e inmutabilidad
- [x] T042 [P] [US5] `tests/integration/billing_lifecycle_test.go::TestBillingExportAuthorizationIsolationAndSingleUseToken` + `tests/feature/billing_lifecycle_test.go`: autorización, aislamiento por tenant, token hash de un solo uso, checksum y marca no fiscal

### Implementation for US5

- [x] T043 [US5] Extender `services/billing/calculator.go`/`terms.go`/`periods.go` con neto/IVA/total/PYG, snapshots inmutables y compatibilidad con `amount`
- [x] T044 [US5] Implementar cierre idempotente con `LockForUpdate`, `BillingPeriod.idempotency_key`, `BillingRecord.idempotency_key` y `pending_review` ante padrón ambiguo/aceptación sin inicio
- [x] T045 [US5] Implementar `services/billing/reconciliation.go`: `RecordPayment`, `ReconcilePayment`, `ReversePayment`, `CreateAdjustment` con auditoría e idempotencia
- [x] T046 [US5] Implementar `services/billing/export.go` y endpoints `handlers/admin/billing_lifecycle.go` + `routes/web.go`: POST auditado, token hash de un solo uso, checksum, comprobante interno no fiscal
- [x] T047 [US5] Actualizar `resources/js/pages/Admin/Billing/Index.vue` y `Subscription.vue` con estados de pagos, conciliación, reversión, ajustes y capacidad; accesibilidad y móvil

---

## Phase 8: Polish & Cross-Cutting Concerns

- [x] T048 [P] Actualizar `docs/precios-facturacion.md` y artefactos 022 con reglas aprobadas vs diseño/pendientes de validación legal/fiscal
- [x] T049 [P] Agregar E2E `tests/e2e/billing-lifecycle.spec.ts` con fixture demo y verificación móvil
- [x] T050 [P] Verificar ausencia de secretos, `resources/content/legal/index.json` sin aprobaciones (`approved=false`) y precios aprobados sin cambios
- [ ] T051 Ejecutar `gofmt`, `go vet`, `go build`, `go test -count=1 ./...`, `go test -race -p 1 ./...`, `bun run check`, `bun run types:check`, `bun run build`, migraciones desde cero y sobre versión anterior; evidencia en PR de feature 022

## Coverage Summary

- FR-001…FR-016 y SC-001…SC-007 cubiertos por T015–T051; pruebas nuevas en `tests/integration/billing_lifecycle_test.go`, `tests/feature/billing_lifecycle_test.go`, `tests/e2e/billing-lifecycle.spec.ts` y tests existentes adaptados a contrato anual/capacidad.


### Evidencia de integración y Analyze

- FR-001–003 y SC-001: prueba exacta, aceptación del representante vigente y fecha
  de inicio verificadas por `TestBillingTrialExactly30DaysAndNoAutomaticCharge`,
  `TestAcceptCommercialStoresPriceAndFirstBillingPeriod` y el escenario comercial.
  La activación inicial por conciliación de pago sigue pendiente en T018.
- FR-004–006 y SC-002/006: `TestBillingCapacityQuoteConfirmation` y
  `TestBillingCapacityReusableExpansionAndReplacement` verifican precio, período,
  revocación económica por condiciones distintas, concurrencia y reemplazos.
- FR-007–009 y SC-003: escenarios de contrato anual y complementos. La ausencia de
  devolución automática sigue sujeta a aprobación de la política.
- FR-010–011/015–016 y SC-004: cancelación, retiro, mora, reactivación y renovación expresa
  con nueva evidencia. `TestBillingCancellationWithdrawalAndExpressRenewal` y
  `TestBillingOverdueRulesPendingVsApproved` cubren los cambios de estado.
- FR-012–014 y SC-005/007: cierre con snapshot, aritmética PYG, pagos, exportaciones
  y distinción no fiscal. El cierre mensual bloquea la emisión si difiere de la
  cotización confirmada.
- El worktree incluye las migraciones de aceptación, facturación y representación.
  Validado PostgreSQL 18.7 desde cero, actualización desde `v0.1.0-rc.5` y reejecución
  sin pendientes. El tag es la referencia utilizada para la prueba, pendiente de
  cotejar con la imagen productiva.
- Chromium a 320 px pasó la vista, el descarte y el reintento sobre respuestas
  simuladas. La confirmación real se ejercitó en los escenarios de integración
  mensual y anual sobre PostgreSQL. WebKit local carece de bibliotecas del host.

- El HEAD funcional `81ab1c5` pasó los siete checks de GitHub, incluidos
  Chromium, WebKit y móvil. El cierre mensual de prueba se ejercitó por el
  scheduler y conservó la cotización autorizada. T051 queda abierto hasta cotejar
  la imagen desplegada y validar la integración del HEAD final en main.
