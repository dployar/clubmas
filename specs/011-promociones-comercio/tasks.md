# Tasks: Club Más — Gestionar promociones desde el comercio

**Input**: Historia 10 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `011-promociones-comercio`

**Dependencias**: Historia 5.

**Tareas**: T137 a T143 (Fase 12) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 12: Historia 10 - Gestionar promociones desde el comercio (Priority: P2)

**Rama y worktree**: `011-promociones-comercio` · **Funcionalidad**: `specs/011-promociones-comercio/`

**Objetivo**: El administrador de comercio crea y edita beneficios con restricciones, siempre sujetos a aprobación

**Prueba independiente**: Un beneficio creado por un comercio queda oculto hasta ser aprobado

### Tests for User Story 10

- [ ] T137 [P] [US10] Prueba de creación desde el comercio en `tests/feature/merchant_benefits_test.go`: queda `pending_approval`
- [ ] T138 [P] [US10] Prueba de edición de un beneficio aprobado en `tests/feature/merchant_benefits_test.go`: vuelve a `pending_approval`
- [ ] T139 [P] [US10] Prueba de aislamiento de comercio en `tests/feature/merchant_benefits_test.go`: administrador de un comercio no edita otro

### Implementation for User Story 10

- [ ] T140 [US10] Implementar el servicio de gestión de beneficios del comercio en `services/benefits/merchant.go`
- [ ] T141 [US10] Implementar el controlador en `handlers/merchant/benefits.go` y la policy en `policies/merchant_benefit.go`
- [ ] T142 [US10] Implementar la gestión de perfil, sucursales y operadores desde el comercio en `handlers/merchant/profile.go`
- [ ] T143 [P] [US10] Crear las páginas `Merchant/Benefits/Index.vue`, `Merchant/Benefits/Form.vue`, `Merchant/Profile.vue` y `Merchant/Branches.vue` en `resources/js/pages/`

**Punto de control**: Las historias P1, 9 y 10 funcionan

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
