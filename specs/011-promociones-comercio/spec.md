# Feature Specification: Club Más — Gestionar promociones desde el comercio

**Feature Branch**: `011-promociones-comercio` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 10 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 10 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 10 - Gestionar promociones desde el comercio (Priority: P2)

Como administrador de comercio, quiero gestionar mis beneficios.

**Why this priority**: Permite que los comercios operen con autonomía, pero el contenido
inicial puede publicarlo el superadministrador.

**Independent Test**: Un administrador de comercio crea y edita un beneficio con
restricciones, lo envía a revisión y lo suspende.

**Acceptance Scenarios**:

1. **Given** un administrador de comercio, **When** crea o edita un beneficio con tipo,
   condiciones, vigencia, días y horarios, sucursales, cupos, límites de canjes y restricciones
    de acumulación, **Then** queda guardado como pendiente de aprobación de Club Más y oculto
    del catálogo; lo mismo aplica al editar un beneficio ya aprobado.
2. **Given** un beneficio propio, **When** el administrador lo suspende,
   **Then** deja de estar disponible.
3. **Given** un administrador de comercio, **When** actualiza el perfil comercial, logotipo,
   imágenes, sucursales y operadores de su comercio,
   **Then** los cambios se guardan para ese comercio únicamente.
4. **Given** un administrador de un comercio, **When** intenta gestionar otro comercio,
   **Then** se le niega el acceso.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-013**: El sistema MUST autorizar cada operación según roles y permisos del usuario en el
  contexto (plataforma, institución, comercio).
- **FR-026**: El sistema MUST permitir asignar administradores y operadores a un comercio y
  restringir su acceso a ese comercio.
- **FR-029**: Todo beneficio creado o editado desde un comercio MUST requerir aprobación de
  Club Más antes de publicarse y MUST permanecer oculto hasta aprobarse; una edición posterior
  de un beneficio ya aprobado también MUST requerir nueva aprobación.
- **FR-030**: El sistema MUST permitir publicar, editar y suspender beneficios; un beneficio
  suspendido o de un comercio inactivo MUST NOT aparecer como disponible.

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
- Desarrollo en la rama `011-promociones-comercio` con su worktree en `.worktrees/011-promociones-comercio/`, según la constitución.
