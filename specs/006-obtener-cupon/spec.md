# Feature Specification: Club Más — Obtener cupón

**Feature Branch**: `006-obtener-cupon` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 2 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 2 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 2 - Obtener cupón (Priority: P1)

Como beneficiario habilitado, quiero generar un cupón para recibir un descuento.

**Why this priority**: Es el paso que convierte un beneficio en algo utilizable en el comercio.

**Independent Test**: Con beneficios publicados y una membresía activa, el beneficiario
obtiene un cupón con QR, código alfanumérico y vencimiento, visible en Mis cupones.

**Acceptance Scenarios**:

1. **Given** un beneficiario autenticado con membresía activa y un beneficio vigente,
   **When** presiona Obtener beneficio, **Then** recibe un cupón con código QR, código
   alfanumérico alternativo, fecha de generación y de vencimiento, y las condiciones.
2. **Given** un usuario no autenticado, **When** presiona Obtener beneficio,
   **Then** se le solicita iniciar sesión y, tras hacerlo, continúa hacia el beneficio.
3. **Given** una membresía pendiente, suspendida, desactivada o vencida, **When** el
   beneficiario intenta obtener un beneficio, **Then** la solicitud se rechaza con un mensaje
   claro y no se genera cupón.
4. **Given** un beneficio sin cupos disponibles, fuera de vigencia o fuera de los días y
   horarios habilitados, **When** se intenta obtener, **Then** la solicitud se rechaza indicando
   el motivo y no se genera cupón.
5. **Given** un límite de canjes por beneficiario o de canjes diarios ya alcanzado,
   **When** se intenta obtener el beneficio, **Then** la solicitud se rechaza y no se genera
   cupón.
6. **Given** un cupón generado, **When** se codifica su QR, **Then** el contenido no incluye
   datos personales del beneficiario.
7. **Given** un beneficiario con cupones, **When** abre Mis cupones,
   **Then** puede consultar los disponibles, utilizados, vencidos y cancelados.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-037**: Al solicitar Obtener beneficio, el sistema MUST verificar autenticación, membresía
  activa, acceso al beneficio, vigencia, disponibilidad (cupos, días y horarios) y límites de
  utilización antes de generar el cupón. "Acceso al beneficio" significa que la membresía
  activa pertenece a una institución con suscripción habilitada; todos los beneficiarios de
  todas las instituciones ven los mismos beneficios, sin exclusividad por empresa o programa.
- **FR-038**: Cada cupón MUST tener un identificador único, difícil de predecir, un código QR y
  un código alfanumérico alternativo, con fecha de generación y de vencimiento.
- **FR-039**: El contenido del QR MUST NOT incluir información personal del beneficiario.
- **FR-040**: La vigencia predeterminada del cupón MUST ser de 48 horas, configurable por
  beneficio.
- **FR-041**: Los cupones MUST tener los estados Generado, Utilizado, Vencido y Cancelado.
- **FR-047**: El sistema MUST permitir cancelar cupones generados.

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
- Desarrollo en la rama `006-obtener-cupon` con su worktree en `.worktrees/006-obtener-cupon/`, según la constitución.
