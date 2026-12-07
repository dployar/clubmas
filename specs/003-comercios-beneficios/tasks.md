# Tasks: Club Más — Gestionar comercios y beneficios

**Input**: Historia 5 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `003-comercios-beneficios`

**Dependencias**: Historia 8.

**Tareas**: T036 a T051 (Fase 4) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 4: Historia 5 - Gestionar comercios y beneficios (Priority: P1)

**Rama y worktree**: `003-comercios-beneficios` · **Funcionalidad**: `specs/003-comercios-beneficios/`

**Objetivo**: El superadministrador incorpora comercios, sucursales, administradores y operadores, y publica beneficios

**Prueba independiente**: Se crea un comercio con una sucursal y un operador, se publica un beneficio y un administrador sin permiso recibe 403

### Tests for User Story 5

- [ ] T036 [P] [US5] Prueba de creación y asignación en `tests/feature/admin_merchants_test.go`
- [ ] T037 [P] [US5] Prueba de aprobación de beneficios en `tests/feature/admin_benefits_test.go`: un beneficio sin aprobar no aparece como publicado
- [ ] T038 [P] [US5] Prueba de estados del beneficio en `tests/unit/benefit_status_test.go`: transiciones de `data-model.md` sección 3

### Implementation for User Story 5

- [ ] T039 [P] [US5] Crear migraciones y modelos de comercios en `models/merchant.go` y `models/merchant_branch.go` según data-model.md: `merchants.slug`, `merchants.logo_path`, `merchants.status`, `merchant_branches.city`, `merchant_branches.weekly_schedule`
- [ ] T040 [P] [US5] Crear migración y modelo de categorías en `models/category.go` según data-model.md: `categories.slug`, `categories.sort_order`
- [ ] T041 [P] [US5] Crear migración y modelo de beneficios en `models/benefit.go` y `models/benefit_branch.go` según data-model.md: `benefits.type`, `benefits.regular_price`, `benefits.discount_value`, `benefits.preferred_price`, `benefits.starts_at`, `benefits.ends_at`, `benefits.coupon_valid_hours`, `benefits.stock`, `benefits.status`, `benefits.approved_by`, `benefits.is_featured`, `benefits.weekly_schedule`, `benefits.approved_at`, `benefit_branch.branch_id`
- [ ] T042 [US5] Implementar el servicio de beneficios y el cálculo de ahorro en `services/benefits/service.go` según data-model.md: `benefits.max_redemptions_per_member`, `benefits.max_redemptions_per_day`, `benefits.no_accumulation`
- [ ] T043 [US5] Implementar policies de comercios y beneficios en `policies/merchant.go` y `policies/benefit.go`
- [ ] T044 [US5] Implementar la administración de comercios, sucursales y usuarios en `handlers/admin/merchants.go`, `handlers/admin/branches.go` y `handlers/admin/merchant_users.go`
- [ ] T045 [US5] Implementar la administración de categorías en `handlers/admin/categories.go`
- [ ] T046 [US5] Implementar la aprobación, rechazo y publicación de beneficios en `handlers/admin/benefits.go`
- [ ] T047 [US5] Registrar las rutas de administración en `routes/web.go` y añadirlas a `contracts/routes.md`
- [ ] T048 [P] [US5] Implementar subida y validación de logotipos e imágenes en `services/merchants/images.go` hacia el disco `public`
- [ ] T049 [P] [US5] Crear las páginas `Admin/Merchants/Index.vue`, `Admin/Merchants/Form.vue`, `Admin/Merchants/Show.vue` y `Admin/Benefits/Review.vue` en `resources/js/pages/`
- [ ] T050 [P] [US5] Crear las páginas `Admin/Categories/Index.vue` y `Admin/Branches/Form.vue` en `resources/js/pages/`
- [ ] T051 [US5] Crear el seeder de demostración con las diez categorías y SERINSMAQ LAVADERO en `database/seeders/demo_seeder.go`

**Punto de control**: Las historias 8 y 5 funcionan de forma independiente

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
