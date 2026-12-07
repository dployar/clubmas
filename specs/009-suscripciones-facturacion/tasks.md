# Tasks: Club Más — Gestionar suscripciones y pagos

**Input**: Historia 7 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `009-suscripciones-facturacion`

**Dependencias**: Historia 4.

**Tareas**: T112 a T126 y T165 (Fase 10) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 10: Historia 7 - Gestionar suscripciones y pagos (Priority: P1)

**Rama y worktree**: `009-suscripciones-facturacion` · **Funcionalidad**: `specs/009-suscripciones-facturacion/`

**Objetivo**: Prueba de 30 días, aceptación comercial, tarifas por empresa, cierre de períodos, registro interno de facturación y pagos manuales

**Prueba independiente**: Se habilita una institución, se cierra un período con 100 membresías activas y el registro es Gs. 1.000.000

### Tests for User Story 7

- [ ] T112 [P] [US7] Prueba de estados de suscripción en `tests/unit/subscription_status_test.go`: transiciones de `data-model.md` sección 5
- [ ] T113 [P] [US7] Prueba de cálculo de facturación en `tests/integration/billing_test.go`: 100 activas y 20 suspendidas facturan Gs. 1.000.000
- [ ] T114 [P] [US7] Prueba de cambios de tarifa en `tests/integration/billing_test.go`: un período cerrado no cambia
- [ ] T115 [P] [US7] Prueba de bloqueo por suscripción en `tests/feature/billing_test.go`: suscripción vencida impide obtener cupones
- [ ] T116 [P] [US7] Prueba de pagos manuales en `tests/feature/payments_test.go`

### Implementation for User Story 7

- [ ] T117 [P] [US7] Crear migración y modelo de tarifas en `models/pricing_plan.go` según data-model.md: `pricing_plans.price_per_member`, `pricing_plans.starts_at`, `pricing_plans.ends_at`, `pricing_plans.organization_id`
- [ ] T118 [P] [US7] Crear migración y modelo de suscripciones en `models/subscription.go` según data-model.md: `subscriptions.status`, `subscriptions.trial_started_at`, `subscriptions.trial_ends_at`, `subscriptions.commercial_acceptance_at`, `subscriptions.cutoff_day`, `subscriptions.accepted_by`
- [ ] T119 [P] [US7] Crear migraciones y modelos de períodos, registros y pagos en `models/billing_period.go`, `models/billing_record.go` y `models/payment.go` según data-model.md: `billing_periods.starts_on`, `billing_periods.ends_on`, `billing_records.billable_members`, `billing_records.amount`, `billing_records.is_internal`, `payments.amount`, `payments.paid_on`, `payments.method`, `payments.receipt_path`
- [ ] T120 [US7] Implementar el servicio de suscripciones en `services/billing/subscriptions.go`
- [ ] T121 [US7] Implementar el cierre de períodos en `services/billing/periods.go`: cuenta solo membresías `active` en la fecha de corte y copia la tarifa vigente
- [ ] T122 [US7] Programar el cierre diario a las 00:05 de America/Asuncion en `commands/schedule.go`
- [ ] T123 [US7] Implementar la administración de suscripciones, tarifas, facturación y pagos en `handlers/admin/subscriptions.go`, `handlers/admin/pricing.go` y `handlers/admin/billing.go`
- [ ] T124 [US7] Implementar la vista de suscripción para la empresa en `handlers/organization/subscription.go`
- [ ] T125 [US7] Crear el mailable de próximo vencimiento de prueba en `mails/` y programar su envío
- [ ] T165 [US7] Completar el panel empresarial en `handlers/organization/dashboard.go` y `resources/js/pages/Organization/Dashboard.vue`: cupones utilizados, ahorro total verificable, estado de la suscripción y próxima fecha de facturación (FR-058)
- [ ] T126 [P] [US7] Crear las páginas `Admin/Subscriptions/Form.vue`, `Admin/Billing/Index.vue` y `Organization/Subscription.vue` en `resources/js/pages/`

**Punto de control**: Todo el MVP P1 funciona

## Dependencies & Execution Order

Orden dentro de la fase: pruebas primero (deben fallar), luego modelos, servicios, controladores
y páginas. Las tareas marcadas [P] pueden ejecutarse en paralelo.

## Implementation Strategy

Completar la fase, validarla de forma independiente según su "Prueba independiente" y los
escenarios de `specs/001-clubmas-mvp/quickstart.md`, y solicitar autorización antes de integrarla
en `main`.

## Notes

- [P] = archivos distintos, sin dependencias
- Verificar que las pruebas fallan antes de implementar
- Conventional Commits; un commit por tarea o grupo lógico
