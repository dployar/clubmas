# Tasks: Commercial Billing Lifecycle

**Input**: Design documents from `specs/022-commercial-billing-lifecycle/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/billing-lifecycle.md
**Tests**: requeridos por la constitución (concurrencia, aislamiento, facturación) aunque la spec no tenga sección formal de Test Coverage.
**Estado**: plan de ejecución futura; **NO IMPLEMENTAR** hasta aprobación expresa de las reglas pendientes (propietario, abogado, contador).

**Formato**: `[ID] [P?] [Story] Descripción (ruta exacta)`

---

## Phase 1: Setup (Shared Infrastructure)

- [ ] T001 [P] Confirmar worktree `.worktrees/022-commercial-billing-lifecycle`, estado limpio sobre `c8b0736` y que `spec.md`, `plan.md`, `tasks.md` mantienen las reglas pendientes sin activar
- [ ] T002 [P] Inventariar tablas y tests actuales de `services/billing`, `models/`, `handlers/admin/` y `tests/**/billing*` sin modificar precios ni migraciones existentes

---

## Phase 2: Foundational (Blocking Prerequisites)

**⚠️ CRITICAL**: ninguna historia comienza hasta implementar y probar los fundamentos, únicamente tras aprobación expresa.

- [ ] T003 Crear migración `database/migrations/<fecha>_extend_commercial_billing_lifecycle.go` con `billing_rule_settings`: `BillingRuleSetting.rule_key`, `BillingRuleSetting.status`, `BillingRuleSetting.value`, `BillingRuleSetting.approved_by`, `BillingRuleSetting.approved_at`, `BillingRuleSetting.source_ref`, `BillingRuleSetting.effective_from`, `BillingRuleSetting.effective_until`, `BillingRuleSetting.created_at` de `data-model.md`; índice único `(rule_key, effective_from)`
- [ ] T004 [P] Crear en la misma migración `contracted_slots`: `ContractedSlot.subscription_id`, `ContractedSlot.organization_id`, `ContractedSlot.slot_code`, `ContractedSlot.status`, `ContractedSlot.opened_on`, `ContractedSlot.closed_on`, `ContractedSlot.source`, `ContractedSlot.created_at`, `ContractedSlot.updated_at` de `data-model.md`; únicos e índices indicados
- [ ] T005 [P] Crear en la misma migración `slot_assignments`: `SlotAssignment.slot_id`, `SlotAssignment.membership_id`, `SlotAssignment.assigned_from`, `SlotAssignment.assigned_to`, `SlotAssignment.reason`, `SlotAssignment.replaced_assignment_id`, `SlotAssignment.created_by`, `SlotAssignment.created_at`, `SlotAssignment.updated_at` de `data-model.md`; CHECK de fechas e índices únicos parciales de asignación vigente
- [ ] T006 [P] Ampliar `subscriptions` con `Subscription.billing_anchor`, `Subscription.contract_started_on`, `Subscription.contract_ends_on`, `Subscription.cancellation_requested_at`, `Subscription.cancellation_effective_on`, `Subscription.renewal_mode`, `Subscription.trial_consumed` de `data-model.md`; defaults seguros (`day_1`, `manual`, `false`)
- [ ] T007 [P] Ampliar `billing_periods` y `billing_records` con `BillingPeriod.period_kind`, `BillingPeriod.period_number`, `BillingPeriod.rule_snapshot`, `BillingPeriod.idempotency_key` y `BillingRecord.net_amount`, `BillingRecord.tax_amount`, `BillingRecord.total_amount`, `BillingRecord.currency`, `BillingRecord.discount_amount`, `BillingRecord.rule_snapshot`, `BillingRecord.record_kind`, `BillingRecord.source_record_id`, `BillingRecord.fiscal_document_status`, `BillingRecord.idempotency_key` de `data-model.md`; CHECKs de importes y estado fiscal interno
- [ ] T008 [P] Ampliar `payments` con `Payment.idempotency_key`, `Payment.status`, `Payment.reconciled_by`, `Payment.reconciled_at`, `Payment.reversed_at`, `Payment.reversal_reason` y crear `billing_adjustments` con `BillingAdjustment.billing_record_id`, `BillingAdjustment.kind`, `BillingAdjustment.net_amount`, `BillingAdjustment.tax_amount`, `BillingAdjustment.total_amount`, `BillingAdjustment.reason`, `BillingAdjustment.approved_by`, `BillingAdjustment.idempotency_key`, `BillingAdjustment.created_at` de `data-model.md`
- [ ] T009 [P] Crear `subscription_lifecycle_events` con `SubscriptionLifecycleEvent.subscription_id`, `SubscriptionLifecycleEvent.event_type`, `SubscriptionLifecycleEvent.occurred_at`, `SubscriptionLifecycleEvent.effective_on`, `SubscriptionLifecycleEvent.actor_user_id`, `SubscriptionLifecycleEvent.reason`, `SubscriptionLifecycleEvent.metadata`, `SubscriptionLifecycleEvent.idempotency_key` y `billing_exports` con `BillingExport.requested_by`, `BillingExport.organization_id`, `BillingExport.filters`, `BillingExport.sha256`, `BillingExport.row_count`, `BillingExport.download_token_hash`, `BillingExport.expires_at`, `BillingExport.downloaded_at`, `BillingExport.created_at` de `data-model.md`; trigger append-only en eventos de ciclo
- [ ] T010 [P] Crear modelos `models/billing_rule_setting.go`, `models/contracted_slot.go`, `models/slot_assignment.go`, `models/billing_adjustment.go`, `models/subscription_lifecycle_event.go`, `models/billing_export.go` y ampliar `models/subscription.go`, `models/billing_period.go`, `models/billing_record.go`, `models/payment.go` con los campos y constantes de `data-model.md`
- [ ] T011 Implementar `services/billing/rules.go`: resolución versionada de reglas `approved|pending`, lectura de `BillingRuleSetting.status`, `BillingRuleSetting.value`, `BillingRuleSetting.effective_from`, `BillingRuleSetting.effective_until`; una regla `pending` devuelve bloqueo controlado y nunca valor operativo definitivo (FR-001, FR-003, FR-004, FR-011)
- [ ] T012 [P] Implementar `services/billing/calendar.go` con anclaje `day_1` y `anniversary` parametrizado por `Subscription.billing_anchor`, zona `America/Asuncion` y sin prorrateo; pruebas unitarias de meses 28–31 y bordes de período
- [ ] T013 [P] Implementar helpers de auditoría, idempotencia y snapshots en `services/billing/` usando `tenancy.Write`, `BillingPeriod.idempotency_key`, `BillingRecord.idempotency_key`, `Payment.idempotency_key`, `BillingAdjustment.idempotency_key`, `SubscriptionLifecycleEvent.idempotency_key` de `data-model.md`; sin PII innecesaria en logs
- [ ] T014 [P] Agregar pruebas de migración y restricciones en `tests/integration/billing_lifecycle_schema_test.go`: defaults seguros, `BillingRuleSetting.status=pending` inerte, CHECK de importes, unicidad de idempotencia y appends de `SubscriptionLifecycleEvent`

**Checkpoint**: fundamentos y snapshots listos sin activar ninguna regla propuesta.

---

## Phase 3: User Story 1 — Prueba gratuita y primer período pago (Priority: P1) 🎯 MVP

**Goal**: prueba exacta de 30 días sin conversión automática; contratación expresa con primer período completo sin cobro retroactivo.

**Independent Test**: prueba iniciada 15/02 vence 17/03 sin cargo; contratación expresa inicia período completo según anclaje aprobado.

### Tests for US1

- [ ] T015 [P] [US1] `tests/unit/billing_trial_test.go`: duración exacta 30 días, vencimiento sin extensión automática, borde de zona horaria America/Asuncion
- [ ] T016 [P] [US1] `tests/feature/billing_trial_test.go`: vencer sin aceptación suspende acceso y no crea `BillingPeriod` pago ni `BillingRecord`; aceptación expresa registra `Subscription.commercial_acceptance_at`, `Subscription.trial_consumed`, `Subscription.contract_started_on`, `Subscription.contract_ends_on` y primera factura sin retroactivo (FR-001, FR-002, FR-003)

### Implementation for US1

- [ ] T017 [US1] Extender `services/billing/subscriptions.go` y `models/subscription.go` para prueba de 30 días idempotente, `Subscription.trial_consumed`, vencimiento sin cargo y transición a suspendida sin conversión automática (FR-001, FR-002)
- [ ] T018 [US1] Extender `AcceptCommercial` en `services/billing/subscriptions.go` para usar `Subscription.billing_anchor` aprobado, fijar `Subscription.contract_started_on`/`Subscription.contract_ends_on`, `Subscription.renewal_mode=manual` y crear/abrir primer período completo sin prorrateo ni cobro retroactivo (FR-003, FR-016)
- [ ] T019 [US1] Implementar eventos `trial_started`, `trial_expired`, `accepted`, `period_opened` en `services/billing/lifecycle.go` y persistir `SubscriptionLifecycleEvent.*` de `data-model.md`
- [ ] T020 [US1] Implementar en `handlers/admin/subscriptions.go` y `resources/js/pages/` los estados móviles/AA de prueba vencida, contratación expresa y primer período; errores y estados vacíos en español (FR-001, FR-002, FR-003)

**Checkpoint**: US1 funcional y verificable con datos ficticios.

---

## Phase 4: User Story 2 — Plazas contratadas, altas, bajas, reemplazos y reactivaciones (Priority: P1)

**Goal**: modelo evaluado de plazas reutilizables con asignaciones efectivas; altas/bajas/reemplazos verificables sin doble cobro.

**Independent Test**: 15 plazas + alta de la 16ª, baja de una y reemplazo en la misma plaza; importes y registro conforme a la regla aprobada, con `pending_review` si está pendiente.

### Tests for US2

- [ ] T021 [P] [US2] `tests/integration/billing_slots_test.go`: crear/asignar/liberar `ContractedSlot` y `SlotAssignment`, impedir dos asignaciones vigentes a la misma plaza o membresía, conservar historial al dar de baja (FR-004, FR-005, SC-006)
- [ ] T022 [P] [US2] `tests/unit/billing_additions_replacements_test.go`: alternativas A/B de `additional_charge_mode`, reemplazo mismo período sin doble plaza, baja reflejada al período siguiente, reactivación sin doble cobro (FR-004, FR-005, FR-006, SC-002, SC-006)
- [ ] T023 [P] [US2] `tests/feature/billing_additions_test.go`: cierre con regla `additional_charge_mode=pending` queda `pending_review` sin cargo; con regla aprobada en fixture emite cálculo correcto y auditado

### Implementation for US2

- [ ] T024 [US2] Implementar `services/billing/slots.go`: alta/baja/reemplazo/transferencia con `ContractedSlot.*` y `SlotAssignment.*` de `data-model.md`, transacciones y bloqueo para una sola asignación vigente; reemplazo vincula `SlotAssignment.replaced_assignment_id` (FR-004, FR-005)
- [ ] T025 [US2] Adaptar `services/billing/periods.go` y `services/billing/lines.go` para reconstruir plazas/asignaciones efectivas al corte; contar plazas ocupadas y resolver `additional_charge_mode` solo si está `approved` (FR-004, FR-005, FR-006)
- [ ] T026 [US2] Implementar reactivación en `services/billing/subscriptions.go`/`lifecycle.go` sin duplicar período pagado, registrando evento y bloqueando doble cobro con restricciones únicas (FR-006, SC-002)
- [ ] T027 [US2] Implementar endpoints y UI futura en `handlers/organization/` para plazas, asignaciones y consulta de altas/bajas, con aislamiento por organización y validación server-side (FR-004, FR-005, FR-006)

**Checkpoint**: US2 funcional de forma independiente con datos ficticios y reglas aprobadas en fixture o bloqueo controlado.

---

## Phase 5: User Story 3 — Contratos anuales y complementario (Priority: P2)

**Goal**: contrato anual anticipado con descuento 10%, protección 12 meses y complementario por altas en meses restantes; ejemplo verificado.

**Independent Test**: anual de 15 + 5 altas en mes 3 → neto Gs. 450.000, IVA ilustrativo Gs. 45.000, total Gs. 495.000; baja voluntaria sin devolución automática salvo aprobación.

### Tests for US3

- [ ] T028 [P] [US3] `tests/unit/billing_annual_lifecycle_test.go`: descuento 10% sobre mínimo y adicionales con truncamiento entero; cálculo del ejemplo corregido 450.000/45.000/495.000; protección de precio 12 meses (FR-007, FR-008, SC-003)
- [ ] T029 [P] [US3] `tests/integration/billing_annual_complement_test.go`: período anual de 12 meses, complemento por altas en mes 3 con `BillingRecord.record_kind=annual_complement`, `BillingRecord.source_record_id`, sin duplicar mínimo; una baja voluntaria no genera devolución automática si la regla está `pending` (FR-007, FR-008, FR-009, FR-013)

### Implementation for US3

- [ ] T030 [US3] Implementar `services/billing/annual.go`: período anual de 12 meses, `Subscription.annual_prepaid_at` solo con pago completo, descuento anual aprobado, protección `Subscription.protected_until` y `Subscription.terms_snapshot` (FR-007)
- [ ] T031 [US3] Implementar emisión de `annual_complement` con `annual_complement_mode` aprobado, meses restantes incluyendo mes de activación, `BillingRecord.discount_amount`, `BillingRecord.net_amount`, `BillingRecord.tax_amount`, `BillingRecord.total_amount` de `data-model.md`; si la regla de devolución/reembolso no está aprobada no ejecutar devolución (FR-007, FR-008, FR-009)
- [ ] T032 [US3] Integrar en `services/billing/periods.go` el vínculo `BillingRecord.source_record_id`, `BillingPeriod.period_kind`, `BillingPeriod.period_number` y snapshot `BillingRecord.rule_snapshot`/`BillingRecord.terms_snapshot` (FR-007, FR-012, FR-013)
- [ ] T033 [US3] Agregar UI/contrato en `handlers/admin/billing.go` y `resources/js/pages/` para consultar desglose anual/complementario con PYG entero, estados de error y accesibilidad AA (FR-012, FR-014)

**Checkpoint**: US3 verificada con ejemplo aritmético exacto y snapshots inmutables.

---

## Phase 6: User Story 4 — Cancelación, mora y suspensión (Priority: P2)

**Goal**: cancelación efectiva al fin del período sin deshabilitar acceso antes; mora/suspensión solo con regla aprobada y trazabilidad de eventos.

**Independent Test**: período pagado hasta 30/04, solicitud 20/04 mantiene acceso hasta 30/04 sin cargo al 01/05; mora registra eventos sin borrar historial según regla aprobada.

### Tests for US4

- [ ] T034 [P] [US4] `tests/feature/subscription_cancellation_test.go`: solicitud en período pagado mantiene `Subscription.EffectiveStatus` habilitado hasta `Subscription.cancellation_effective_on`, no crea cargo siguiente, sin renovación automática; autorización admin/organización y aislamiento (FR-010, FR-016, SC-004)
- [ ] T035 [P] [US4] `tests/integration/billing_lifecycle_overdue_test.go`: regla de mora `pending` no suspende automáticamente; con regla aprobada en fixture registra `overdue`/`suspended` en `SubscriptionLifecycleEvent` sin borrar historial ni cupones ya emitidos (FR-015, SC-007)

### Implementation for US4

- [ ] T036 [US4] Implementar `services/billing/lifecycle.go` con solicitud de cancelación usando `Subscription.cancellation_requested_at`, `Subscription.cancellation_effective_on`, `Subscription.contract_ends_on`, `Subscription.renewal_mode` de `data-model.md`; separar solicitud de efecto y bloquear renovación automática (FR-010, FR-011, FR-016)
- [ ] T037 [US4] Integrar en `handlers/organization/` y `resources/js/pages/` la solicitud/consulta de cancelación con mensajes claros, confirmación accesible y sin bloqueo anticipado (FR-010, FR-011)
- [ ] T038 [US4] Parametrizar mora y suspensión en `services/billing/lifecycle.go` con reglas `approved|pending` de `BillingRuleSetting.*`; registrar eventos `overdue`, `suspended`, `reactivated` y respetar cupones ya emitidos según regla aprobada (FR-015)

**Checkpoint**: US4 verificada sin deshabilitaciones anticipadas y con reglas pendientes inertes.

---

## Phase 7: User Story 5 — Facturación, conciliación y exportación contable (Priority: P2)

**Goal**: registros con neto/IVA/total PYG, snapshots inmutables, comprobante interno no fiscal, cierres idempotentes y conciliación trazable.

**Independent Test**: cierre con 20 colaboradores muestra neto 200.000, IVA ilustrativo 20.000, total 220.000; reenvío concurrente no duplica; exportación contable solo con comprobantes internos identificados.

### Tests for US5

- [ ] T039 [P] [US5] `tests/unit/billing_tax_totals_test.go`: separación neto/IVA/total PYG con alícuota configurable (0 si `tax_rate_percent` pending); descuento anual y truncamiento; 20 colaboradores → 200.000/20.000/220.000 con fixture ilustrativo (FR-012, SC-005)
- [ ] T040 [P] [US5] `tests/integration/billing_close_concurrency_test.go`: cierre y pago reenviados concurrentemente con misma clave son idempotentes; no duplican `BillingRecord` ni `Payment`; registro emitido no cambia por tarifa posterior (FR-013, SC-002, SC-005)
- [ ] T041 [P] [US5] `tests/integration/billing_reconciliation_test.go`: pagos parciales/totales, conciliación y reversión; diferencia crea `BillingAdjustment` nuevo y no modifica registro cerrado; aislamiento por tenant (FR-013, FR-015)
- [ ] T042 [P] [US5] `tests/feature/billing_export_test.go`: exportación POST auditada solo admin de plataforma, token de un solo uso almacenado como hash, checksum verificable, filtro por tenant, `is_internal=true` y `fiscal_document_status=not_applicable_internal` (FR-013, FR-014, SC-007)

### Implementation for US5

- [ ] T043 [US5] Implementar `services/billing/calculator.go`/`terms.go` extendiendo el cálculo existente con `BillingRecord.net_amount`, `BillingRecord.tax_amount`, `BillingRecord.total_amount`, `BillingRecord.currency`, `BillingRecord.discount_amount` y `BillingRecord.fiscal_document_status` de `data-model.md`, manteniendo compatibilidad con `amount` y pruebas actuales (FR-012, FR-014)
- [ ] T044 [US5] Implementar cierre idempotente y con bloqueo en `services/billing/periods.go` con `BillingPeriod.idempotency_key`, `BillingRecord.idempotency_key`, snapshots inmutables y `pending_review` ante reglas faltantes o padrón ambiguo (FR-011, FR-013, FR-015)
- [ ] T045 [US5] Implementar `services/billing/reconciliation.go` para pagos, conciliación, reversión y ajustes usando `Payment.*` y `BillingAdjustment.*` de `data-model.md`; sin editar registros cerrados y con auditoría (FR-013, FR-015)
- [ ] T046 [US5] Implementar `services/billing/export.go` y endpoints en `handlers/admin/billing.go` con `BillingExport.*` de `data-model.md`, token hash de un solo uso, checksum y leyenda de comprobante interno no fiscal (FR-013, FR-014, SC-007)
- [ ] T047 [US5] Implementar pantallas futuras en `resources/js/pages/` para cierres, pagos, conciliación y exportación con estados carga/error/vacío, móvil y WCAG 2.2 AA (FR-012, FR-014)

**Checkpoint**: US5 verificada con snapshots, concurrencia y exportación verificable.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [ ] T048 [P] Actualizar `docs/precios-facturacion.md` solo cuando exista aprobación, distinguiendo reglas aprobadas de pendientes y sin cambiar valores de precios
- [ ] T049 [P] Agregar pruebas E2E en `tests/e2e/billing-lifecycle.spec.ts` con fixtures ficticios: contratación, cancelación programada y estados accesibles a 375/768/1024 px (FR-011, FR-012)
- [ ] T050 [P] Verificar ausencia de secretos y de cambios en `resources/content/legal/index.json` (`approved=false`), precios aprobados, SIFEN y pasarelas de pago
- [ ] T051 Ejecutar `gofmt`, `go vet`, `go test -race -p 1 -count=1 ./...`, `go build`, `bun run check`, `bun run types:check`, `bun run build` y actualizar `quickstart.md` con resultados reales

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: sin dependencias.
- **Foundational (Phase 2)**: bloquea todas las historias; requiere aprobación de implementación y reglas `approved` para activar comportamiento definitivo.
- **US1 (P1)** y **US2 (P1)**: dependen de Foundational; pueden implementarse en paralelo si se respeta el modelo de plazas compartido.
- **US3 (P2)** depende de US1/US2 para snapshots y altas; **US4 (P2)** depende de US1/US3 para períodos; **US5 (P2)** depende de Foundational y se integra con US1–US4.
- **Polish**: depende de todas las historias aprobadas.

### Within Each User Story

- Tests primero y deben fallar antes de implementar.
- Modelos/migraciones antes de servicios; servicios antes de handlers/UI.
- Reglas `pending` no desbloquean cálculos definitivos; los fixtures de prueba pueden aprobar reglas solo en base aislada y deben declararlo.

### Parallel Opportunities

- T003–T009 (migraciones por grupo), T010, T012–T014 en Setup/Foundational.
- Tests de cada US pueden escribirse en paralelo entre archivos distintos.
- US1 y US2 pueden avanzar en paralelo tras Phase 2 con acuerdo sobre `ContractedSlot`/`SlotAssignment`.

---

## Implementation Strategy

### MVP First (US1 + fundamentos mínimos)

1. Completar Setup.
2. Completar Foundational solo cuando exista autorización de implementación; mantener flags `pending`.
3. Implementar US1 y validar prueba/primer período con datos ficticios.
4. Detenerse y revisar con propietario antes de activar cobros.

### Incremental Delivery

1. Fundamentos → reglas `pending` seguras.
2. US1 prueba/contratación → validar.
3. US2 plazas/altas/reemplazos → validar; requiere decisión sobre A/B y reemplazo.
4. US3 anual → validar ejemplo 450.000/45.000/495.000.
5. US4 cancelación/mora → requiere D-06/D-07.
6. US5 facturación/conciliación/exportación → requiere validación contable/IVA/SIFEN.

## Notes

- `[P]` indica archivos distintos sin dependencia pendiente; no ejecuta implementación por sí solo.
- `[Story]` mapea cada tarea a US1–US5.
- Ninguna tarea autoriza modificar precios aprobados, activar reglas pendientes, aprobar documentos legales ni desplegar.
- Los campos de `data-model.md` citados son la fuente canónica de restricciones; no duplicar ni contradecir sus valores.
