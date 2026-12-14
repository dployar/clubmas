# Feature Specification: Club Más — Gestionar comercios y beneficios

**Feature Branch**: `003-comercios-beneficios` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-08

**Input**: Historia de usuario 5 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 5 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 5 - Gestionar comercios y beneficios (Priority: P1)

Como administrador de Club Más, quiero incorporar comercios y publicar beneficios.

**Why this priority**: Los beneficios publicados son el contenido del catálogo.

**Independent Test**: El superadministrador crea un comercio con sucursales y un
administrador de comercio; se publica un beneficio y aparece en el catálogo del portal.

**Acceptance Scenarios**:

1. **Given** un superadministrador, **When** crea un comercio con nombre, logotipo,
   descripción, contacto, sucursales (dirección, ciudad, horarios) y estado,
   **Then** el comercio queda registrado.
2. **Given** un comercio, **When** el superadministrador asigna administradores y operadores,
   **Then** esos usuarios acceden al portal de comercios solo para ese comercio.
3. **Given** un beneficio creado con tipo (porcentual, importe fijo, precio preferencial,
   promoción, gratuito o cortesía), precio habitual cuando corresponda, condiciones,
   vigencia, sucursales habilitadas y límites, **When** se publica,
   **Then** aparece en el catálogo.
4. **Given** un beneficio publicado, **When** se suspende,
   **Then** desaparece del catálogo y sus cupones pendientes se rechazan al validarse.
5. **Given** un beneficio creado por un administrador de comercio,
   **When** se envía a revisión, **Then** queda oculto hasta que el superadministrador lo
   apruebe.
6. **Given** un comercio, **When** se marca temporalmente inactivo,
   **Then** sus beneficios dejan de mostrarse como disponibles.
7. **Given** el beneficio de SERINSMAQ LAVADERO (ducha y aspirado, precio habitual
   Gs. 80.000, 10% de descuento, precio preferencial Gs. 72.000), **When** se muestra,
   **Then** el ahorro visible es Gs. 8.000, y solo se publica cuando sus condiciones hayan
   sido aprobadas.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-025**: El sistema MUST permitir crear y administrar comercios con perfil, logotipo,
  imágenes, descripción, contacto, sucursales (ubicación, ciudad, horarios) y estado.
- **FR-026**: El sistema MUST permitir asignar administradores y operadores a un comercio y
  restringir su acceso a ese comercio.
- **FR-027**: El sistema MUST soportar beneficios de tipo descuento porcentual, descuento de
  importe fijo, precio preferencial, promoción especial, beneficio gratuito y servicio de
  cortesía.
- **FR-028**: Cada beneficio MUST tener condiciones, vigencia, sucursales habilitadas y, cuando
  se configuren, cupos disponibles, canjes máximos por beneficiario, canjes máximos diarios,
  días y horarios, vigencia de cupón y restricciones de acumulación. Los límites de canjes
  por beneficiario y de canjes diarios se descuentan al generarse el cupón; un cupón vencido
  o cancelado no devuelve el lugar.
- **FR-029**: Todo beneficio creado o editado desde un comercio MUST requerir aprobación de
  Club Más antes de publicarse y MUST permanecer oculto hasta aprobarse; una edición posterior
  de un beneficio ya aprobado también MUST requerir nueva aprobación.
- **FR-030**: El sistema MUST permitir publicar, editar y suspender beneficios; un beneficio
  suspendido o de un comercio inactivo MUST NOT aparecer como disponible.
- **FR-031**: El sistema MUST permitir administrar las categorías del catálogo.
- **FR-032**: El sistema MUST permitir incorporar nuevos comercios y beneficios sin modificar
  el producto.
- **FR-066**: El sistema MUST mantener un registro de auditoría de las operaciones sensibles
  (cambios de roles y permisos, membresías, beneficios, suscripciones, tarifas, facturación y
  pagos, y aprobaciones de solicitudes).
- **FR-067**: Los registros y mensajes de error MUST NOT exponer datos personales.
- **FR-068**: El sistema MUST incluir datos de demostración claramente identificados como
  ficticios; Hospicenter y Cooperativa Nazareth MUST NOT figurar como clientes ni aparecer en
  el sitio público mientras no confirmen su afiliación.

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
- Desarrollo en la rama `003-comercios-beneficios` con su worktree en `.worktrees/003-comercios-beneficios/`, según la constitución.
