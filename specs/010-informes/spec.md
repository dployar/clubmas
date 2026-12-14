# Feature Specification: Club Más — Informes empresariales y paneles

**Feature Branch**: `010-informes` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 9 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 9 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 9 - Informes empresariales y paneles (Priority: P2)

Como administrador empresarial, quiero conocer la utilización y el ahorro generado.

**Why this priority**: Aporta la evidencia de valor que justifica la suscripción, pero no es
necesaria para el flujo principal.

**Independent Test**: Con beneficiarios y canjes registrados, el administrador consulte el
panel y los informes de su institución filtrados por período.

**Acceptance Scenarios**:

1. **Given** un administrador empresarial, **When** abre su panel,
   **Then** ve beneficiarios habilitados, registrados y que utilizaron descuentos, cupones
   utilizados, ahorro total verificable, estado de la suscripción y próxima fecha de
   facturación de su institución.
2. **Given** informes de adopción, utilización, ahorro, categorías más utilizadas y evolución
   mensual, **When** se filtran por período, **Then** muestran solo los datos de ese período.
3. **Given** un informe, **When** se calcula el ahorro, **Then** corresponde a la suma de los
   descuentos de los canjes confirmados.
4. **Given** un administrador de una empresa, **When** consulta informes,
   **Then** nunca obtiene datos de otras instituciones y los informes usan datos agregados.
5. **Given** un administrador de comercio, **When** abre su panel,
   **Then** ve beneficios activos, cupones generados, utilizados, tasa de canje y estadísticas
   por período de su comercio.
6. **Given** un superadministrador, **When** abre la administración general,
   **Then** ve los indicadores de empresas (afiliadas, en prueba, de pago), comercios activos,
   beneficiarios (habilitados, activos), cupones (generados, utilizados), ingresos recurrentes
   mensuales, conversión de pruebas y cancelaciones empresariales.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-058**: El panel empresarial MUST mostrar beneficiarios habilitados, registrados y con
  uso, cupones utilizados, ahorro total verificable, estado de suscripción y próxima fecha de
  facturación.
- **FR-059**: Los informes empresariales MUST cubrir adopción, utilización, ahorro, categorías
  más utilizadas y evolución mensual, con filtro por período y datos agregados.
- **FR-060**: El panel de comercio MUST mostrar beneficios activos, cupones generados y
  utilizados, tasa de canje y estadísticas por período.
- **FR-061**: La administración general MUST permitir gestionar empresas, comercios,
  sucursales, usuarios, roles, beneficiarios, membresías, invitaciones, categorías, beneficios,
  cupones, canjes, suscripciones, tarifas, períodos de prueba, facturación, pagos, solicitudes
  comerciales, contenido público y registros de auditoría.
- **FR-062**: La administración general MUST mostrar empresas afiliadas, en prueba y de pago,
  comercios activos, beneficiarios habilitados y activos, cupones generados y utilizados,
  ingresos recurrentes mensuales, conversión de pruebas y cancelaciones empresariales.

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
- Desarrollo en la rama `010-informes` con su worktree en `.worktrees/010-informes/`, según la constitución.
