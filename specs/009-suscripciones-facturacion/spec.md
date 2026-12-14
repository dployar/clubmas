# Feature Specification: Club Más — Gestionar suscripciones y pagos

**Feature Branch**: `009-suscripciones-facturacion` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 7 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 7 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 7 - Gestionar suscripciones y pagos (Priority: P1)

Como administrador de Club Más, quiero gestionar pruebas gratuitas y suscripciones.

**Why this priority**: Es la fuente de ingresos; la prueba gratuita y la tarifa deben
calcularse de forma correcta y trazable.

**Independent Test**: Se aprueba una empresa, se activa la prueba de 30 días, se configuran
tarifas, se acepta comercialmente el pago, se genera el registro de facturación del período y
se registra un pago manual.

**Acceptance Scenarios**:

1. **Given** una empresa aprobada, **When** se habilita efectivamente el servicio,
   **Then** su suscripción pasa a En prueba durante 30 días desde ese momento.
2. **Given** una suscripción en prueba, **When** pasan 30 días sin aceptación comercial,
   **Then** pasa a Vencida y la empresa y sus beneficiarios pierden el acceso a los beneficios,
   con aviso previo del vencimiento.
3. **Given** una suscripción con aceptación comercial registrada, **When** comienza el
   período de pago, **Then** pasa a Activa.
4. **Given** una tarifa de Gs. 10.000 por empleado habilitado al mes y 100 empleados
   habilitados, **When** se cierra un período de facturación,
   **Then** el importe del registro es Gs. 1.000.000.
5. **Given** una empresa con 100 membresías Activas y 20 Suspendidas, **When** se cierra el
   período, **Then** solo se facturan las 100 Activas.
6. **Given** una empresa con tarifa propia, **When** se factura, **Then** se aplica esa tarifa
   en lugar de la general.
7. **Given** un período facturado, **When** cambian la cantidad de empleados o la tarifa,
   **Then** los períodos ya cerrados no varían y los nuevos usan los valores vigentes.
8. **Given** un registro de facturación, **When** el superadministrador registra un pago
   manual con fecha, importe y comprobante cuando corresponda,
   **Then** el estado de pago del registro se actualiza y queda en el historial.
9. **Given** registros de facturación internos, **When** se muestran,
   **Then** se identifican como internos y no como facturas tributarias válidas.
10. **Given** una suscripción, **When** se consulta, **Then** se ven el plan, la tarifa, la
   cantidad facturable, el importe mensual, el historial de facturación y el estado de pagos.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-049**: Cada institución MUST tener una suscripción independiente con los estados
  Pendiente, En prueba, Activa, Vencida, Suspendida y Cancelada.
- **FR-050**: La prueba gratuita MUST durar 30 días y MUST comenzar cuando se habilita
  efectivamente el servicio.
- **FR-051**: El sistema MUST permitir configurar tarifas por empresa y por programa, con una
  tarifa inicial de Gs. 10.000 mensuales por empleado habilitado.
- **FR-052**: El sistema MUST exigir una aceptación comercial registrada antes de iniciar el
  período de pago.
- **FR-053**: El sistema MUST generar, en cada fecha de corte configurable, un registro interno
  de facturación con la cantidad de beneficiarios habilitados facturados, la tarifa aplicada y
  el importe (cantidad × tarifa). Se consideran empleados habilitados únicamente las
  membresías Activas en la fecha de corte; las Pendiente, Suspendidas, Desactivadas y Vencidas
  no se facturan.
- **FR-054**: El sistema MUST conservar el historial de beneficiarios facturados y de tarifas
  por período.
- **FR-055**: El sistema MUST permitir registrar pagos manuales, con comprobante cuando
  corresponda, y consultar vencimientos.
- **FR-056**: Los registros internos MUST mostrarse como tales y MUST NOT presentarse como
  facturas tributarias válidas.
- **FR-057**: Solo una suscripción En prueba o Activa MUST permitir el acceso a los beneficios
  de la institución. Una suscripción Pendiente (aún no habilitada), Vencida, Suspendida o
  Cancelada MUST impedirlo.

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
- Desarrollo en la rama `009-suscripciones-facturacion` con su worktree en `.worktrees/009-suscripciones-facturacion/`, según la constitución.
