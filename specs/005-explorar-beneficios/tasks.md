# Tasks: Club Más — Explorar beneficios

**Input**: Historia 1 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `005-explorar-beneficios`

**Dependencias**: Historias 5 y 4.

**Tareas**: T065 a T075 (Fase 6) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 6: Historia 1 - Explorar beneficios (Priority: P1) 🎯 MVP

**Rama y worktree**: `005-explorar-beneficios` · **Funcionalidad**: `specs/005-explorar-beneficios/`

**Objetivo**: Portal del beneficiario con inicio, catálogo con filtros y búsqueda, detalle de comercio y de beneficio

**Prueba independiente**: Un beneficiario con membresía activa busca, filtra y consulta un beneficio; las promociones vencidas no aparecen

### Tests for User Story 1

- [x] T065 [P] [US1] Prueba del catálogo en `tests/feature/catalog_test.go`: filtros por categoría, comercio, ciudad, tipo y disponibilidad, y búsqueda por nombre
- [x] T066 [P] [US1] Prueba de visibilidad en `tests/feature/catalog_test.go`: beneficios suspendidos, vencidos o de comercio inactivo no aparecen
- [x] T067 [P] [US1] Prueba de acceso al portal en `tests/feature/beneficiary_access_test.go`: usuario sin membresía activa no entra

### Implementation for User Story 1

- [x] T068 [US1] Implementar la consulta de catálogo en `services/benefits/catalog.go` con filtros validados contra listas permitidas
- [x] T069 [US1] Implementar el portal del beneficiario en `handlers/beneficiary/home.go`, `handlers/beneficiary/benefits.go` y `handlers/beneficiary/merchants.go`
- [x] T070 [US1] Implementar favoritos en `models/favorite.go` (según data-model.md: `favorites.user_id`, `favorites.benefit_id`), `services/benefits/favorites.go` y `handlers/beneficiary/favorites.go`
- [x] T071 [US1] Añadir la comprobación de correo verificado y membresía activa a las rutas `/app` en `routes/web.go`
- [x] T072 [P] [US1] Crear el diseño con navegación móvil de cinco entradas en `resources/js/layouts/Beneficiary.vue`
- [x] T073 [P] [US1] Crear las páginas `Beneficiary/Home.vue`, `Beneficiary/Benefits/Index.vue`, `Beneficiary/Benefits/Show.vue`, `Beneficiary/Merchants/Show.vue` y `Beneficiary/Favorites.vue` en `resources/js/pages/`
- [x] T074 [P] [US1] Crear los tipos de props del catálogo en `resources/js/types/catalog.ts`
- [x] T075 [P] [US1] Implementar estados de carga, error, éxito y vacío en las páginas del portal con `resources/js/components/Status.vue`

**Punto de control**: La historia 1 funciona de forma independiente (MVP de exploración)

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
