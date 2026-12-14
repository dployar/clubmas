# Feature Specification: Club Más — Landing pública y solicitud comercial

**Feature Branch**: `008-landing` | **Created**: 2026-12-06 | **Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: Historia de usuario 6 de la especificación del producto (`specs/001-clubmas-mvp/spec.md`).

Esta funcionalidad implementa la historia de usuario 6 del producto. La especificación del
producto, su modelo de datos, sus contratos y su investigación técnica son la fuente de verdad
compartida y se aplican íntegramente aquí.

## User Scenarios & Testing *(mandatory)*

### User Story 6 - Landing pública y solicitud comercial (Priority: P1)

Como visitante, quiero entender Club Más y solicitar información comercial.

**Why this priority**: Es la puerta de entrada de empresas y comercios.

**Independent Test**: Un visitante abre la landing desde el móvil, entiende la propuesta,
consulta cómo funciona y las condiciones, y envía una solicitud de demo.

**Acceptance Scenarios**:

1. **Given** un visitante, **When** abre la landing, **Then** ve el encabezado (Inicio, Cómo
   funciona, Beneficios, Para empresas, Comercios aliados, Iniciar sesión, Solicitar demo), el
   hero con el título "Beneficios reales para tu equipo.", su descripción, los botones
   "Afiliá a tu empresa" y "Ver cómo funciona", y una representación del portal en un teléfono.
2. **Given** la landing, **When** el visitante la recorre, **Then** encuentra la propuesta de
   valor, las categorías, el paso a paso de cómo funciona, la sección para empresas, la
   sección para comercios, el beneficio destacado y el pie de página.
3. **Given** las categorías, **When** una no tiene beneficios disponibles,
   **Then** se oculta o se identifica claramente como próxima incorporación.
4. **Given** el formulario de solicitud, **When** se envía con nombre comercial, razón social,
   RUC, responsable de contacto, correo electrónico, teléfono, cantidad aproximada de
   beneficiarios y tipo de programa, **Then** la solicitud queda registrada para revisión.
5. **Given** el formulario de solicitud, **When** faltan datos obligatorios o el correo es
   inválido, **Then** se muestran los errores por campo y no se registra la solicitud.
6. **Given** solicitudes registradas, **When** el superadministrador las revisa,
   **Then** puede aprobarlas o rechazarlas con un motivo; al aprobarse, la empresa queda
   registrada y su responsable es invitado a acceder al panel.
7. **Given** la landing, **When** se consulta desde un teléfono, **Then** todo el contenido y
   los formularios se usan correctamente.
8. **Given** un motor de búsqueda, **When** indexa el sitio, **Then** encuentra metadatos
   por página, URLs descriptivas, URL canónica, mapa del sitio, fichero de robots y datos para
   compartir en redes; los paneles privados no se indexan.

## Requirements *(mandatory)*

Requisitos del producto que cubre esta funcionalidad (texto canónico en
`specs/001-clubmas-mvp/spec.md`):

- **FR-001**: El sistema MUST mostrar una landing pública responsive con encabezado, hero,
  propuesta de valor, categorías, cómo funciona, sección para empresas, sección para comercios,
  beneficio destacado y pie de página, usando el mockup aprobado como referencia visual.
- **FR-002**: El sistema MUST ocultar las categorías sin beneficios disponibles o marcarlas como
  próximas incorporaciones.
- **FR-003**: El sistema MUST mostrar en la sección de empresas la prueba de 30 días, la tarifa
  de Gs. 10.000 mensuales por empleado habilitado y el resto de la propuesta, sin costo inicial
  de implementación sujeto a condiciones comerciales aprobadas.
- **FR-004**: El sistema MUST mostrar en la sección de comercios la afiliación gratuita, sin
  mensualidades y sin comisiones durante la etapa inicial.
- **FR-005**: El sistema MUST mostrar el beneficio destacado solo cuando sus condiciones hayan
  sido aprobadas, y MUST permitir configurarlo.
- **FR-006**: El pie de página MUST incluir contacto, términos y condiciones, política de
  privacidad, preguntas frecuentes, acceso empresarial, acceso para comercios y redes sociales
  configurables.
- **FR-007**: El sitio público MUST proveer, por página, metadatos, URL descriptiva y canónica,
  además de mapa del sitio, fichero de robots y datos para compartir en redes, y MUST impedir
  la indexación de los paneles privados.
- **FR-008**: El sistema MUST permitir que un visitante envíe una solicitud de demo o
  afiliación con nombre comercial, razón social, RUC, responsable de contacto, correo
  electrónico, teléfono, cantidad aproximada de beneficiarios, tipo de programa y mensaje
  opcional, validando los datos obligatorios.
- **FR-009**: El sistema MUST permitir al superadministrador revisar, aprobar o rechazar
  solicitudes comerciales; al aprobarse, la empresa queda registrada y su responsable recibe
  acceso al panel administrativo.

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
- Desarrollo en la rama `008-landing` con su worktree en `.worktrees/008-landing/`, según la constitución.
