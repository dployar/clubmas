# Tasks: Club Más — Obtener cupón

**Input**: Historia 2 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `006-obtener-cupon`

**Dependencias**: Historia 1.

**Tareas**: T076 a T086 (Fase 7) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 7: Historia 2 - Obtener cupón (Priority: P1)

**Rama y worktree**: `006-obtener-cupon` · **Funcionalidad**: `specs/006-obtener-cupon/`

**Objetivo**: Generación de cupones con verificaciones, código único, QR, código alfanumérico, vigencia y estados

**Prueba independiente**: Un beneficiario habilitado obtiene un cupón con QR y código; uno sin membresía activa o con límites agotados recibe un rechazo claro

### Tests for User Story 2

- [ ] T076 [P] [US2] Prueba de generación en `tests/feature/coupon_issue_test.go`: crea cupón con vencimiento a 48 horas
- [ ] T077 [P] [US2] Prueba de rechazos en `tests/feature/coupon_issue_test.go`: membresía inactiva, cupos agotados, fuera de horario y límites alcanzados
- [ ] T078 [P] [US2] Prueba de concurrencia de límites en `tests/integration/coupon_limits_test.go`: generaciones simultáneas no superan el límite por beneficiario

### Implementation for User Story 2

- [ ] T079 [US2] Crear migración y modelo de cupones en `models/coupon.go` según data-model.md: `coupons.id`, `coupons.code_encrypted`, `coupons.code_hash`, `coupons.status`, `coupons.organization_membership_id`, `coupons.benefit_id`, `coupons.generated_at`, `coupons.expires_at`, `coupons.used_at`, `coupons.cancelled_at`
- [ ] T080 [US2] Implementar la generación de código y su hash en `services/coupons/code.go` según `contracts/coupon.md`
- [ ] T081 [US2] Implementar la generación del cupón en `services/coupons/issue.go`: transacción con bloqueo de la membresía y todas las verificaciones de `contracts/coupon.md`
- [ ] T082 [US2] Validar la librería de QR (`github.com/skip2/go-qrcode`) y generar la imagen con contenido `CLUBMAS-1:<código>` en `services/coupons/qr.go`
- [ ] T083 [US2] Implementar el controlador en `handlers/beneficiary/coupons.go` con listado por estado, detalle, QR y cancelación
- [ ] T084 [US2] Implementar la policy de propiedad del cupón en `policies/coupon.go`
- [ ] T085 [P] [US2] Crear las páginas `Beneficiary/Coupons/Index.vue` y `Beneficiary/Coupons/Show.vue` en `resources/js/pages/`
- [ ] T086 [P] [US2] Crear los tipos de props de cupones en `resources/js/types/coupon.ts`

**Punto de control**: Las historias 1 y 2 funcionan juntas; el beneficiario obtiene su cupón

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
