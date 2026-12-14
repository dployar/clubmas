# Feature Specification: Club Más — Gestionar beneficiarios

**Feature Branch**: `004-beneficiarios` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-08

**Input**: Historia de usuario 4 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 4 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 4 - Gestionar beneficiarios (Priority: P1)

Como administrador empresarial, quiero gestionar empleados y miembros autorizados.

**Why this priority**: Sin beneficiarios habilitados nadie puede usar los beneficios.

**Independent Test**: El administrador invita a un beneficiario, el beneficiario se registra,
verifica su correo y queda con membresía activa, accesible para el portal.

**Acceptance Scenarios**:

1. **Given** un administrador empresarial, **When** invita a un beneficiario por correo
   electrónico, **Then** el beneficiario recibe una invitación y puede registrarse y verificar
   su correo.
2. **Given** el enlace exclusivo de afiliación de una empresa, **When** una persona solicita
   acceso mediante ese enlace, **Then** se crea una solicitud pendiente de aprobación y la
   persona no accede a beneficios hasta ser aprobada.
3. **Given** una solicitud pendiente, **When** el administrador la aprueba,
   **Then** la membresía queda Activa; **When** la rechaza, **Then** no se crea membresía activa.
4. **Given** una membresía activa, **When** el administrador la suspende o desactiva,
   **Then** el beneficiario deja de poder generar ni canjear cupones de esa membresía.
5. **Given** una membresía suspendida o desactivada, **When** el administrador la reactiva,
   **Then** vuelve a estar Activa.
6. **Given** un administrador de una empresa, **When** consulta o gestiona beneficiarios,
   **Then** solo ve y modifica los de su institución, aunque reciba identificadores de otra.
7. **Given** un administrador empresarial, **When** busca y filtra beneficiarios por estado,
   **Then** obtiene solo los de su institución que cumplen el criterio.
8. **Given** una cuenta existente con correo verificado, **When** es invitada o aprobada en
   otra institución, **Then** se añade una membresía a la cuenta existente sin crear una
   cuenta duplicada.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-017**: El sistema MUST permitir a los administradores empresariales invitar
  beneficiarios por correo electrónico o enlace individual.
- **FR-018**: Cada institución MUST tener un enlace exclusivo de afiliación que crea solicitudes
  pendientes; el enlace por sí solo MUST NOT conceder acceso.
- **FR-019**: El sistema MUST permitir aprobar o rechazar solicitudes de acceso.
- **FR-020**: El sistema MUST mantener las membresías en los estados Pendiente, Activa,
  Suspendida, Desactivada y Vencida, y MUST permitir activar, suspender y desactivar
  membresías.
- **FR-021**: El sistema MUST impedir que una membresía distinta de Activa genere o canjee
  cupones.
- **FR-022**: El sistema MUST permitir buscar y filtrar beneficiarios de la propia institución
  y exportarlos en CSV únicamente a sus administradores empresariales.
- **FR-063**: El sistema MUST restringir toda operación protegida a los datos de la institución
  o comercio del usuario, validando en el servidor cualquier identificador recibido.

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
- Desarrollo en la rama `004-beneficiarios` con su worktree en `.worktrees/004-beneficiarios/`, según la constitución.
