# Feature Specification: Club Más — Importación masiva de beneficiarios

**Feature Branch**: `012-importacion-beneficiarios` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 11 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 11 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 11 - Importación masiva de beneficiarios (Priority: P2)

Como administrador empresarial, quiero importar beneficiarios mediante CSV o Excel.

**Why this priority**: Acelera la incorporación en empresas grandes, pero puede incorporarse
después del flujo de invitaciones y aprobaciones.

**Independent Test**: Se carga un archivo, se obtiene una vista previa con errores y
duplicados y, al confirmar, se crean las invitaciones o membresías sin duplicar cuentas.

**Acceptance Scenarios**:

1. **Given** un archivo válido, **When** se carga, **Then** se muestra una vista previa de los
   registros antes de confirmar.
2. **Given** un archivo con columnas inválidas, filas con errores o registros duplicados,
   **When** se carga, **Then** se informa el error por fila y por motivo.
3. **Given** una vista previa, **When** el administrador confirma la importación,
   **Then** solo se importan las filas válidas, sin cuentas duplicadas y dentro de su
   institución.
4. **Given** una importación, **When** se realiza una baja masiva,
   **Then** las membresías indicadas pasan a Desactivada.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-022**: El sistema MUST permitir buscar, filtrar y exportar beneficiarios de la propia
  institución.
- **FR-023**: El sistema MUST importar beneficiarios desde archivos CSV y Excel con vista
  previa, validación de columnas y registros, detección de duplicados, errores por fila,
  confirmación previa y altas y bajas masivas.

### Key Entities

Ver `specs/001-clubmas-mvp/data-model.md`.

## Success Criteria *(mandatory)*

Los criterios de éxito medibles son los de `specs/001-clubmas-mvp/spec.md` (SC-001 a SC-011); los
escenarios de validación aplicables están en `specs/001-clubmas-mvp/quickstart.md`.

## Clarifications

### Session 2026-12-06

- Q: ¿Qué beneficiarios cuentan como "empleado habilitado" al calcular la factura mensual de una empresa? → A: Solo las membresías Activas al cierre del período.
- Q: ¿Todos los beneficiarios de todas las empresas ven los mismos beneficios, o un comercio puede ofrecer un beneficio solo a ciertas empresas o programas? → A: Todos los beneficiarios ven los mismos beneficios; los beneficios no se limitan por empresa ni por programa.

## Assumptions

- Los supuestos y el glosario de términos son los de la especificación del producto.
- Desarrollo en la rama `012-importacion-beneficiarios` con su worktree en `.worktrees/012-importacion-beneficiarios/`, según la constitución.
