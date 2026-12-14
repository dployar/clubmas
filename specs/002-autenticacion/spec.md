# Feature Specification: Club Más — Autenticación y cuentas

**Feature Branch**: `002-autenticacion` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-08

**Input**: Historia de usuario 8 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 8 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 8 - Autenticación y cuentas (Priority: P1)

Como usuario, quiero acceder a mi cuenta de forma segura y mantenerla actualizada.

**Why this priority**: Toda función privada depende de una sesión segura y de la verificación
del correo.

**Independent Test**: Un usuario invitado se registra, verifica su correo, inicia y cierra
sesión, recupera su contraseña y actualiza su perfil.

**Acceptance Scenarios**:

1. **Given** un usuario con cuenta, **When** inicia sesión con credenciales válidas,
   **Then** accede al portal que corresponde a sus roles.
2. **Given** una cuenta sin correo verificado, **When** intenta usar funciones privadas,
   **Then** se le solicita verificar el correo.
3. **Given** un usuario que olvidó su contraseña, **When** solicita recuperarla,
   **Then** recibe un enlace de uso temporal y puede definir una nueva.
4. **Given** reintentos fallidos repetidos de inicio de sesión o recuperación,
   **When** se supera el límite, **Then** el acceso se limita temporalmente.
5. **Given** un usuario autenticado, **When** cierra sesión en un dispositivo,
   **Then** esa sesión deja de ser válida y puede consultar sus sesiones activas.
6. **Given** un usuario, **When** actualiza su perfil,
   **Then** solo se le piden datos personales necesarios y los cambios se guardan.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-010**: El sistema MUST permitir inicio de sesión, cierre de sesión, recuperación de
  contraseña, verificación de correo electrónico y actualización de perfil.
- **FR-011**: El sistema MUST permitir el registro únicamente mediante invitación o solicitud
  autorizada; no MUST existir registro libre.
- **FR-012**: El sistema MUST limitar los reintentos de inicio de sesión y de recuperación de
  contraseña.
- **FR-013**: El sistema MUST autorizar cada operación según roles y permisos del usuario en el
  contexto (plataforma, institución, comercio).
- **FR-014**: El sistema MUST permitir que un usuario pertenezca a varias instituciones y
  comercios con roles distintos.
- **FR-015**: El sistema MUST permitir a un usuario consultar y cerrar sus sesiones activas.
- **FR-016**: El sistema MUST solicitar únicamente los datos personales necesarios y MUST NOT
  exigir número de cédula.
- **FR-024**: El sistema MUST NOT crear cuentas duplicadas para un mismo usuario.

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
- Desarrollo en la rama `002-autenticacion` con su worktree en `.worktrees/002-autenticacion/`, según la constitución.
