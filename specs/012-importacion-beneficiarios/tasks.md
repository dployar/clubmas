# Tasks: Club Más — Importación masiva de beneficiarios

**Input**: Historia 11 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `012-importacion-beneficiarios`

**Dependencias**: Historia 4.

**Tareas**: T144 a T153 (Fase 13) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 13: Historia 11 - Importación masiva de beneficiarios (Priority: P2)

**Rama y worktree**: `012-importacion-beneficiarios` · **Funcionalidad**: `specs/012-importacion-beneficiarios/`

**Objetivo**: Importación CSV y Excel con vista previa, errores por fila, duplicados, confirmación y baja masiva

**Prueba independiente**: Un archivo con filas válidas, duplicadas e inválidas muestra la vista previa y al confirmar solo importa las válidas

### Tests for User Story 11

- [x] T144 [P] [US11] Prueba de vista previa CSV en `tests/integration/import_test.go`: errores por fila según `contracts/beneficiary-import.md`
- [x] T145 [P] [US11] Prueba de confirmación en `tests/integration/import_test.go`: solo filas válidas, sin cuentas duplicadas
- [x] T146 [P] [US11] Prueba de aislamiento en `tests/integration/import_test.go`: una vista previa no se confirma desde otra institución
- [x] T147 [P] [US11] Prueba de baja masiva en `tests/integration/import_test.go`

### Implementation for User Story 11

- [x] T148 [US11] Validar la librería Excel (`github.com/xuri/excelize/v2`) e implementar el lector de CSV y Excel en `services/memberships/import_reader.go`
- [x] T149 [US11] Implementar la validación por fila y la vista previa en `services/memberships/import_preview.go` con los códigos de error del contrato
- [x] T150 [US11] Implementar la confirmación y la baja masiva en `services/memberships/import_commit.go`
- [x] T151 [US11] Implementar el controlador en `handlers/organization/imports.go`
- [x] T152 [US11] Implementar la exportación CSV de beneficiarios en `handlers/organization/export.go`, permitida únicamente a usuarios con rol `org_admin` en esa institución
- [x] T153 [P] [US11] Crear las páginas `Organization/Members/Import.vue` y `Organization/Members/ImportPreview.vue` en `resources/js/pages/`

**Punto de control**: Las once historias funcionan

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
