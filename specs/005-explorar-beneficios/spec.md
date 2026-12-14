# Feature Specification: Club Más — Explorar beneficios

**Feature Branch**: `005-explorar-beneficios` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-09

**Input**: Historia de usuario 1 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 1 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explorar beneficios (Priority: P1)

Como beneficiario, quiero explorar comercios y descuentos para encontrar beneficios relevantes.

**Why this priority**: Es el punto de entrada al valor del producto. Sin catálogo no hay
beneficio que obtener.

**Independent Test**: Con un beneficiario autenticado y una membresía activa, se puede abrir
el portal, buscar y filtrar beneficios y consultar sus condiciones; entrega valor de
información aunque el canje aún no exista.

**Acceptance Scenarios**:

1. **Given** un beneficiario con membresía activa, **When** abre el portal,
   **Then** ve saludo personalizado, estado de su membresía, buscador, categorías,
   beneficios destacados, comercios aliados y nuevas promociones.
2. **Given** el catálogo, **When** filtra por categoría, comercio, ciudad, tipo de beneficio o
   disponibilidad, **Then** solo se muestran los beneficios que cumplen todos los filtros.
3. **Given** el catálogo, **When** busca por nombre, **Then** se muestran los comercios y
   beneficios cuyo nombre coincide.
4. **Given** un beneficio, **When** abre su detalle, **Then** ve comercio, descripción,
   imágenes, precio habitual (cuando corresponda), precio preferencial, descuento,
   condiciones, vigencia, sucursales participantes y el botón Obtener beneficio.
5. **Given** un comercio, **When** abre su detalle, **Then** ve nombre, logotipo, descripción,
   sucursales con ubicación y horarios, contacto y beneficios disponibles.
6. **Given** una promoción vencida o suspendida, **When** se consulta el catálogo,
   **Then** no aparece como disponible.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-033**: El portal del beneficiario MUST mostrar inicio (saludo, estado de membresía,
  buscador, categorías, destacados, comercios aliados, novedades), catálogo con filtros por
  categoría, comercio, ciudad, tipo de beneficio y disponibilidad, y detalle de comercio y de
  beneficio.
- **FR-034**: El sistema MUST NOT mostrar promociones vencidas o suspendidas como disponibles.
- **FR-035**: El portal MUST incluir la navegación móvil Inicio, Beneficios, Mis cupones,
  Favoritos y Perfil, y MUST permitir marcar beneficios como favoritos.
- **FR-036**: El perfil del beneficiario MUST mostrar sus datos, instituciones asociadas, estado
  de membresías, historial de beneficios y ahorro acumulado verificable.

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
- Desarrollo en la rama `005-explorar-beneficios` con su worktree en `.worktrees/005-explorar-beneficios/`, según la constitución.
