# Feature Specification: Club Más — Canjear cupón

**Feature Branch**: `007-canjear-cupon` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 3 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 3 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 3 - Canjear cupón (Priority: P1)

Como operador de comercio, quiero validar un cupón para aplicar el descuento.

**Why this priority**: Cierra el circuito del beneficio en el comercio y protege la integridad
de los canjes.

**Independent Test**: Con un cupón generado, un operador autorizado lo escanea o lo introduce
manualmente, consulta el beneficio, confirma el canje y el cupón queda utilizado de forma
permanente.

**Acceptance Scenarios**:

1. **Given** un operador autorizado del comercio correcto y un cupón generado y vigente,
   **When** escanea el QR o introduce el código alfanumérico,
   **Then** ve el beneficio, el comercio, la sucursal habilitada y el estado de validez.
2. **Given** un cupón válido consultado, **When** el operador confirma el canje,
   **Then** el cupón pasa a estado Utilizado, se registra quién, cuándo, dónde y qué beneficio
   se canjeó, y se muestra la confirmación con el descuento a aplicar.
3. **Given** un cupón ya utilizado, **When** se intenta validar de nuevo,
   **Then** se rechaza y se indica que ya fue utilizado.
4. **Given** dos intentos simultáneos de canje del mismo cupón, **When** se procesan,
   **Then** solo uno prospera y el otro se rechaza.
5. **Given** un cupón vencido o cancelado, **When** se intenta validar,
   **Then** se rechaza indicando el motivo.
6. **Given** un cupón de otro comercio o de una sucursal no habilitada, **When** se intenta
   validar, **Then** se rechaza indicando que no corresponde a ese comercio o sucursal.
7. **Given** un cupón cuya membresía fue suspendida o desactivada, **When** se intenta
   validar, **Then** se rechaza.
8. **Given** un cupón de un beneficio suspendido o de un comercio inactivo,
   **When** se intenta validar, **Then** se rechaza.
9. **Given** un usuario que no es operador autorizado, **When** intenta validar un cupón,
   **Then** se le niega el acceso.
10. **Given** una interrupción de la conexión durante la confirmación, **When** se reintenta,
    **Then** el cupón termina como utilizado una sola vez o sigue disponible; nunca se
    registran dos canjes.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-042**: El sistema MUST permitir al operador validar un cupón escaneando el QR o
  introduciendo el código manualmente, consultar el beneficio y confirmar el canje.
- **FR-043**: El sistema MUST validar los cupones en el servidor, únicamente con conexión
  (sin modo sin conexión), y MUST impedir canjes
  duplicados, incluidos intentos simultáneos.
- **FR-044**: El sistema MUST rechazar cupones vencidos, cancelados, de otro comercio o de una
  sucursal no habilitada, de membresías no activas y de beneficios suspendidos.
- **FR-045**: Solo operadores autorizados del comercio correspondiente MUST poder confirmar un
  canje.
- **FR-046**: Cada canje confirmado MUST registrar beneficiario, beneficio, comercio, sucursal,
  operador, fecha y hora, y descuento aplicado.
- **FR-048**: El sistema MUST NOT procesar los pagos de las compras en los comercios.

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
- Desarrollo en la rama `007-canjear-cupon` con su worktree en `.worktrees/007-canjear-cupon/`, según la constitución.
