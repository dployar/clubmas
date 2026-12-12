# Tasks: Piloto corporativo en Paraguay

**Input**: Design documents from `specs/013-piloto-corporativo-paraguay/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/routes.md, quickstart.md

**Tests**: Incluidas porque la constitución exige pruebas automatizadas para autenticación, autorización, aislamiento, membresías, cupones y facturación, y porque los criterios de éxito de la spec son verificables por pruebas.

**Organization**: Tareas agrupadas por historia de usuario para que cada una sea implementable y verificable por separado.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: puede ejecutarse en paralelo (archivos distintos, sin dependencias pendientes)
- **[Story]**: US1, US2 o US3
- Cada tarea incluye la ruta exacta del archivo a modificar

## Path Conventions

Monolito único en la raíz del repositorio: `handlers/`, `middleware/`, `models/`, `services/`,
`database/`, `routes/`, `resources/js/`, `tests/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirmar el entorno y preparar helpers de prueba.

- [X] T001 Verificar rama, worktree y baseline ejecutando `git branch --show-current` y `go build ./...` en `.worktrees/013-piloto-corporativo-paraguay`
- [X] T002 [P] Agregar helpers de prueba para empresa, programa, membresía y suscripción en `tests/feature/helpers_test.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Esquema y servicios compartidos por las tres historias.

**⚠️ CRITICAL**: Ninguna historia puede empezar hasta completar esta fase.

### Migraciones

- [X] T003 Crear migración para agregar `accepted_price_per_member` y `billing_starts_on` a suscripciones, dejando ambas nullable y documentando que null en una aceptación previa significa "pendiente de revisión" (ver `data-model.md` → `Subscription.accepted_price_per_member`, `Subscription.billing_starts_on`) en `database/migrations/2026_12_12_000000_add_pilot_fields_to_subscriptions_table.go`
- [X] T004 Agregar prueba de integración del esquema nuevo (columnas, default `issued` y `UNIQUE(billing_period_id)`) en `tests/integration/pilot_schema_test.go`
- [X] T005 Crear migración para agregar `line_items`, `status`, `confirmed_by`, `confirmed_at`, `review_note` y `UNIQUE(billing_period_id)` a registros de facturación; antes del índice único, rellenar `status='issued'` y `line_items` con una línea legacy por registro existente, y abortar con un error claro si hay más de un registro por período (ver `data-model.md` → `BillingRecord.line_items`, `BillingRecord.status`, `BillingRecord.confirmed_by`, `BillingRecord.confirmed_at`, `BillingRecord.review_note`) en `database/migrations/2026_12_12_000002_add_pilot_fields_to_billing_records_table.go`
- [X] T006 Crear migración para agregar `reference` a pagos (ver `data-model.md` → `Payment.reference`) en `database/migrations/2026_12_12_000003_add_reference_to_payments_table.go`
- [X] T007 Registrar las tres migraciones nuevas en `database/migrations/migrations.go`

### Modelos

- [X] T008 [P] Exponer los campos nuevos y constantes de estado en `models/subscription.go` y `models/billing_period.go` (ver `data-model.md` → `Subscription.billing_starts_on`, `BillingPeriod.status`)
- [X] T009 [P] Exponer `LineItems`, `Status`, `ConfirmedBy`, `ConfirmedAt`, `ReviewNote` y el estado de pago derivado en `models/billing_record.go` (ver `data-model.md` → `BillingRecord.line_items`, `BillingRecord.status`)
- [X] T010 [P] Exponer `Reference` en `models/payment.go` (ver `data-model.md` → `Payment.reference`) (ver `data-model.md` → `Payment.reference`)

### Servicio de acceso compartido

- [X] T011 Implementar `EnabledMembership`, `AnyEnabledMembership` y `IsInstitutionEnabled` en `services/access/access.go` usando `Subscription.IsEnabled`
- [X] T012 [P] Agregar prueba del servicio de acceso (membresía vencida, habilitada y múltiples instituciones) en `tests/feature/pilot_access_test.go`
- [X] T013 Reemplazar el helper local `subscriptionEnabled` de `services/coupons/issue.go` por `services/access/access.go` y usar `EnabledMembership` para elegir la membresía habilitada al emitir

**Checkpoint**: esquema migrado y acceso compartido probado. Las historias pueden comenzar.

---

## Phase 3: User Story 1 - Usar el club y canjear desde el celular (Priority: P1) 🎯 MVP

**Goal**: El empleado habilitado navega y canjea; el operador valida; el menú respeta el rol; la carga inicial no crea demos en producción.

**Independent Test**: Con una empresa habilitada, recorrer las cinco secciones a los cuatro anchos, generar un cupón y canjearlo como operador; cerrar sesión y volver a la portada.

### Tests for User Story 1

- [X] T014 [P] [US1] Probar acceso a Inicio, Beneficios, Mis cupones, Favoritos y Perfil con membresía habilitada, y bloqueo de catálogo/emisión con prueba vencida en `tests/feature/pilot_access_test.go`
- [X] T015 [P] [US1] Probar cierre de sesión y enlace de marca hacia `/` en `tests/feature/auth_test.go`
- [X] T016 [P] [US1] Probar que un operador de comercio valida y canjea, y que una ruta de otro rol es rechazada por el servidor, en `tests/feature/merchant_roles_test.go`
- [X] T017 [P] [US1] Probar que los seeders demo no crean ni verifican cuentas con `APP_ENV=production` en `tests/unit/seeders_test.go`

### Implementation for User Story 1

- [X] T018 [US1] Crear el middleware de suscripción para rutas de catálogo y emisión en `middleware/subscription.go`
- [X] T019 [US1] Aplicar el middleware solo a catálogo, favoritos, comercios y reclamo de cupón en `routes/web.go`, dejando cupones y perfil accesibles
- [X] T020 [US1] Cambiar el enlace de marca del layout de beneficiario a la portada pública `/` en `resources/js/layouts/Beneficiary.vue`
- [X] T021 [US1] Omitir los seeders `database` y `demo` cuando `config.From(ctx).App.Env == config.Production` en `database/seeders/seeders.go`
- [X] T022 [US1] Agregar un helper de capacidades del rol de comercio y pasarlo como prop desde todos los handlers de `handlers/merchant/` (dashboard, cupones, beneficios, sucursales y perfil)
- [X] T023 [US1] Filtrar los ítems del menú de comercio con las capacidades en `resources/js/layouts/PortalLayout.vue`
- [X] T024 [US1] Verificar con Playwright a 375, 768, 1023 y 1024 px las cinco secciones del portal de beneficiario y corregir desbordes en `resources/js/layouts/Beneficiary.vue`

**Checkpoint**: el flujo del empleado y del operador funciona y está probado de forma independiente.

---

## Phase 4: User Story 2 - Pasar de prueba a suscripción paga (Priority: P1)

**Goal**: La prueba se habilita desde el panel; la aceptación fija tarifa y primer período pago; el vencimiento bloquea solo catálogo y emisión.

**Independent Test**: Iniciar una prueba, aceptar antes y después del vencimiento y comprobar `billing_starts_on`, el bloqueo y la reapertura del acceso.

### Tests for User Story 2

- [X] T025 [P] [US2] Probar inicio de prueba, aceptación temprana, aceptación tardía, vencimiento sin aceptación, canje de cupón existente y acceso por otra institución en `tests/feature/pilot_subscription_test.go`
- [X] T026 [P] [US2] Probar que la aceptación guarda actor, fecha, tarifa y primer período pago, y que un período previo no se factura en `tests/feature/pilot_subscription_test.go`

### Implementation for User Story 2

- [X] T027 [US2] Auditar y mantener el inicio de prueba por acción del administrador en `services/billing/subscriptions.go`
- [X] T028 [US2] Persistir `accepted_price_per_member` y `billing_starts_on` al aceptar, calculando el primer corte igual o posterior al fin de prueba o el siguiente corte si la aceptación es tardía, en `services/billing/subscriptions.go` (ver `data-model.md` → `Subscription.accepted_price_per_member`, `Subscription.billing_starts_on`)
- [X] T029 [US2] Evitar el cierre y cobro de períodos anteriores a `billing_starts_on` en `services/billing/periods.go`
- [X] T030 [US2] Mostrar tarifa acordada, inicio del primer período pago y estados en `handlers/admin/subscriptions.go` y `resources/js/pages/Admin/Subscriptions/Form.vue`
- [X] T031 [US2] Mostrar importe y estado de pago de la empresa en `handlers/organization/subscription.go` y `resources/js/pages/Organization/Subscription.vue`
- [X] T032 [US2] Ajustar los avisos y estados vacíos de acceso suspendido en `resources/js/pages/Beneficiary/Home.vue` y `resources/js/pages/Beneficiary/Benefits/Index.vue`

**Checkpoint**: prueba, aceptación y vencimiento funcionan con sus tres variantes.

---

## Phase 5: User Story 3 - Cerrar el período y registrar el pago (Priority: P1)

**Goal**: El cierre calcula por programa, es idempotente, conserva historial, resuelve cierres atrasados y permite registrar pagos parciales con referencia.

**Independent Test**: Cerrar un período con dos programas y tarifas distintas, reintentar, cambiar datos después y registrar pagos hasta completar el total.

### Tests for User Story 3

- [X] T033 [P] [US3] Probar cierre con dos programas y tarifas distintas, prioridad de tarifa particular, reintento único y cambios posteriores que no alteran el historial en `tests/feature/pilot_billing_test.go`
- [X] T034 [P] [US3] Probar cierre atrasado sin datos → pendiente de revisión, confirmación manual y rechazo de cálculo con el padrón actual en `tests/feature/pilot_billing_test.go`
- [X] T035 [P] [US3] Probar pagos parciales acumulados, referencia de transferencia y transición a pagado solo al alcanzar el total en `tests/feature/pilot_payments_test.go`

### Implementation for User Story 3

- [X] T036 [US3] Refactorizar `ClosePeriod` para agrupar membresías activas por programa, calcular subtotales y guardar `line_items` y totales en `services/billing/periods.go` (ver `data-model.md` → `BillingRecord.line_items`, `BillingRecord.amount`)
- [X] T037 [US3] Reconstruir el padrón al corte desde los timestamps de membresía y marcar `pending_review` cuando no alcance, en `services/billing/periods.go` (ver `data-model.md` → `BillingPeriod.status`, `BillingRecord.status`)
- [X] T038 [US3] Implementar la confirmación manual del registro pendiente en `handlers/admin/billing.go` y la ruta `POST /admin/billing/{record}/confirm` en `routes/web.go` (ver `data-model.md` → `BillingRecord.confirmed_by`, `BillingRecord.confirmed_at`, `BillingRecord.review_note`)
- [X] T039 [US3] Agregar `reference` al formulario y validación de pagos en `handlers/admin/billing.go` (ver `data-model.md` → `Payment.reference`)
- [X] T040 [US3] Mostrar líneas por programa, estado del registro, estado de pago, aviso de registro interno y formulario de confirmación en `resources/js/pages/Admin/Billing/Index.vue`
- [X] T041 [US3] Mantener el estado de pago derivado de la suma de pagos en `models/billing_record.go` y reutilizarlo en `handlers/organization/subscription.go`

**Checkpoint**: las tres historias funcionan de forma independiente y el historial es inmutable.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Verificación final y seguridad.

- [X] T042 [P] Ejecutar `go test ./...`, `npm run types:check` y `npm run build` en el worktree y corregir regresiones
- [X] T043 [P] Completar la verificación responsive de Playwright de las seis pantallas de administración y los portales de empresa y comercio a 375, 768, 1023 y 1024 px, guardando capturas en `.playwright-mcp/`
- [X] T044 Revisar autorización, aislamiento por institución, límites de pago y la nueva ruta de confirmación en `middleware/`, `handlers/admin/billing.go` y `routes/web.go`, y verificar que no existan cargos a comercios (FR-026)
- [X] T045 [P] Actualizar `quickstart.md` si algún comando o escenario cambió durante la implementación
- [X] T046 [P] Implementar el informe del día 15 (empleados que canjearon, ofertas usadas, canjes, uso repetido, ahorro verificable e importe estimado) en `handlers/organization/reports.go` y `resources/js/pages/Organization/Reports.vue`
- [X] T047 [P] Agregar la prueba end-to-end del flujo completo habilitación → canje → aceptación → cierre pago → transferencia en `tests/feature/pilot_flow_test.go`
- [X] T048 Preparar el informe de integración con commits, pruebas y resultados en la descripción de la rama `013-piloto-corporativo-paraguay`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Fase 1)**: sin dependencias.
- **Foundational (Fase 2)**: depende de Setup; bloquea las tres historias.
- **User Stories (Fases 3-5)**: dependen de Foundational. Pueden hacerse en paralelo o en orden P1 → P1 → P1.
- **Polish (Fase 6)**: depende de las historias que se quieran entregar.

### User Story Dependencies

- **US1**: solo depende de Foundational (servicio de acceso y esquema).
- **US2**: depende de Foundational; comparte el servicio de acceso con US1 pero se prueba con sus propias pruebas.
- **US3**: depende de Foundational; no depende de US1 ni US2 para calcular un cierre de prueba, aunque el flujo completo las integra.

### Within Each User Story

- Las pruebas se escriben primero y deben fallar.
- Migraciones/modelos antes que servicios.
- Servicios antes que handlers.
- Handlers antes que la pantalla Vue.
- Cada historia termina con su checkpoint verificable.

### Parallel Opportunities

- T002 y las migraciones T003–T006 pueden hacerse en paralelo si se acuerda el nombre de las columnas.
- T008–T010 son paralelos (archivos de modelo distintos).
- T012, T014–T017 y T025–T026, T033–T035 son paralelos entre archivos de prueba distintos.
- Una vez completada la Fase 2, US1, US2 y US3 pueden encararse por personas distintas.

---

## Parallel Example: User Story 1

```bash
# Pruebas en archivos distintos
Task: "T014 [US1] acceso, vencimiento y canje existente en tests/feature/pilot_access_test.go"
Task: "T015 [US1] logout y enlace de marca en tests/feature/auth_test.go"
Task: "T016 [US1] rol de comercio en tests/feature/merchant_roles_test.go"
Task: "T017 [US1] seeders de producción en tests/unit/seeders_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Completar Fase 1 y Fase 2.
2. Implementar US1.
3. Validar el recorrido del empleado, el canje y la carga inicial en producción.
4. Demostrar el MVP del piloto.

### Incremental Delivery

1. Foundational listo → esquema y acceso compartido.
2. US1 → usar y canjear.
3. US2 → prueba, aceptación y bloqueo.
4. US3 → cierre, historial y pagos.
5. Polish → verificación completa.

Cada incremento conserva las pruebas anteriores en verde.

---

## Notes

- `[P]` solo para archivos distintos y sin dependencia pendiente.
- Cada tarea cita la ruta exacta y, cuando corresponde, el campo canónico de `data-model.md`.
- No se implementa nada fuera de `spec.md`.
- Commitear por tarea o grupo lógico con Conventional Commits.
- Detenerse en cada checkpoint para validar la historia.
