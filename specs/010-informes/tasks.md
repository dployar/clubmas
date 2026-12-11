# Tasks: Club Más — Informes empresariales y paneles

**Input**: Historia 9 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `010-informes`

**Dependencias**: Historias 3 y 7.

**Tareas**: T127 a T136 (Fase 11) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 11: Historia 9 - Informes empresariales y paneles (Priority: P2)

**Rama y worktree**: `010-informes` · **Funcionalidad**: `specs/010-informes/`

**Objetivo**: Panel e informes agregados por institución, panel de comercio e indicadores generales

**Prueba independiente**: Los informes de una institución coinciden con sus canjes y nunca muestran datos de otra

### Tests for User Story 9

- [x] T127 [P] [US9] Prueba de informes por institución en `tests/feature/reports_test.go`: filtro por período y ahorro igual a la suma de canjes
- [x] T128 [P] [US9] Prueba de aislamiento en informes en `tests/feature/reports_test.go`: sin datos de otras instituciones
- [x] T129 [P] [US9] Prueba de indicadores generales en `tests/feature/admin_metrics_test.go`

### Implementation for User Story 9

- [x] T130 [US9] Implementar los informes agregados en `services/reports/organization.go`: adopción, utilización, ahorro, categorías y evolución mensual
- [x] T131 [US9] Implementar las estadísticas de comercio en `services/reports/merchant.go`
- [x] T132 [US9] Implementar los indicadores generales en `services/reports/platform.go`: empresas, comercios, beneficiarios, cupones, ingresos recurrentes y conversión
- [x] T133 [US9] Implementar el controlador de informes en `handlers/organization/reports.go`
- [x] T134 [US9] Implementar la página de indicadores en `handlers/admin/dashboard.go`
- [x] T135 [P] [US9] Crear la página `Organization/Reports.vue` en `resources/js/pages/`
- [x] T136 [P] [US9] Crear la página `Admin/Dashboard.vue` en `resources/js/pages/`

**Punto de control**: Las historias P1 y la historia 9 funcionan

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
