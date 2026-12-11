# Tasks: Club Más — Canjear cupón

**Input**: Historia 3 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `007-canjear-cupon`

**Dependencias**: Historia 2.

**Tareas**: T087 a T098 (Fase 8) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 8: Historia 3 - Canjear cupón (Priority: P1)

**Rama y worktree**: `007-canjear-cupon` · **Funcionalidad**: `specs/007-canjear-cupon/`

**Objetivo**: El operador valida por QR o código y confirma un canje único, con rechazo de todos los casos inválidos

**Prueba independiente**: Un operador autorizado canjea un cupón; un segundo intento, incluido uno simultáneo, se rechaza

### Tests for User Story 3

- [x] T087 [P] [US3] Prueba de consulta y confirmación en `tests/feature/redemption_test.go`
- [x] T088 [P] [US3] Prueba de concurrencia en `tests/integration/redemption_concurrency_test.go`: 20 confirmaciones simultáneas producen un solo canje
- [x] T089 [P] [US3] Prueba de rechazos en `tests/feature/redemption_rejections_test.go`: `used`, `expired`, `cancelled`, `wrong_merchant`, `wrong_branch`, `membership_inactive`, `benefit_unavailable`, `merchant_inactive`
- [x] T090 [P] [US3] Prueba de autorización de operador en `tests/feature/redemption_test.go`: usuario sin rol recibe 403
- [x] T091 [P] [US3] Prueba de QR sin datos personales en `tests/unit/coupon_qr_test.go`: el contenido solo contiene el prefijo y el código

### Implementation for User Story 3

- [x] T092 [US3] Crear migración y modelo de canjes en `models/redemption.go` según data-model.md: `redemptions.coupon_id` (único), `redemptions.coupon_id`, `redemptions.merchant_branch_id`, `redemptions.redeemed_by`, `redemptions.redeemed_at`, `redemptions.amount_saved`
- [x] T093 [US3] Implementar la consulta de validez en `services/coupons/validate.go` con los códigos de razón de `contracts/coupon.md`
- [x] T094 [US3] Implementar la confirmación en `services/coupons/redeem.go`: transacción con `LockForUpdate`, actualización condicionada e inserción del canje con auditoría
- [x] T095 [US3] Implementar los controladores en `handlers/merchant/coupons.go` y la policy de operador en `policies/redemption.go`
- [x] T096 [US3] Validar la librería de lectura de QR y crear el componente de escaneo por cámara en `resources/js/components/CouponScanner.vue` (prueba técnica 6 de `research.md`)
- [x] T097 [US3] Crear la página de inicio del portal de comercio en `handlers/merchant/dashboard.go` y `resources/js/pages/Merchant/Dashboard.vue`, con el acceso a la validación de cupones; los indicadores del comercio llegan con la historia 9 (T131)
- [x] T098 [P] [US3] Crear las páginas `Merchant/Coupons/Scan.vue` y `Merchant/Coupons/Result.vue` en `resources/js/pages/`

**Punto de control**: Circuito completo: obtener, presentar y canjear un cupón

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
