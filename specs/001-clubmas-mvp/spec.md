# Feature Specification: Club Más MVP

**Feature Branch**: `(una rama y un worktree por historia; ver Metodología de implementación)`

**Created**: 2026-12-06

**Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-11

**Input**: User description: "Club Más — Product Specification" (especificación de producto del MVP)

## User Scenarios & Testing *(mandatory)*

### Resumen del producto

Club Más es una plataforma SaaS B2B2C paraguaya de beneficios corporativos y fidelización
de clientes. Empresas, instituciones, cooperativas y otros programas ofrecen descuentos y
beneficios de una red de comercios aliados a sus empleados, clientes y socios (beneficiarios).

Experiencia principal:

1. El beneficiario accede a Club Más.
2. Explora los comercios y beneficios.
3. Selecciona un beneficio.
4. Presiona Obtener beneficio.
5. Recibe un código QR y un código alfanumérico.
6. Presenta el cupón en el comercio.
7. El comercio valida el cupón.
8. El beneficiario recibe el descuento.

La experiencia debe ser sencilla y funcionar desde navegadores móviles y de escritorio,
sin instalar aplicaciones nativas.

Contexto comercial:

- Marca: Club Más. Mercado inicial: Paraguay; cobertura inicial propuesta Asunción y
  Gran Asunción.
- Proveedor tecnológico: Dployar. Primer comercio aliado: SERINSMAQ LAVADERO.
- Prospectos empresariales iniciales: Hospicenter y Cooperativa Nazareth. Son prospectos
  privados y no deben presentarse como clientes confirmados.

Roles:

- **Superadministrador**: administra la plataforma completa.
- **Administrador empresarial**: gestiona una empresa, institución o programa de beneficios.
- **Administrador de comercio**: gestiona comercios, sucursales, operadores y beneficios.
- **Operador de comercio**: valida y confirma cupones.
- **Beneficiario**: accede a los beneficios mediante una membresía institucional autorizada.

Un usuario puede pertenecer a varias instituciones y tener roles distintos según el contexto.

## Clarifications

### Session 2026-12-06

- Q: ¿Qué beneficiarios cuentan como "empleado habilitado" al calcular la factura mensual de una empresa? → A: Solo las membresías Activas al cierre del período.
- Q: ¿Todos los beneficiarios de todas las empresas ven los mismos beneficios, o un comercio puede ofrecer un beneficio solo a ciertas empresas o programas? → A: Todos los beneficiarios ven los mismos beneficios; los beneficios no se limitan por empresa ni por programa.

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

---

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

---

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

---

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

---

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

---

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

---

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

---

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

---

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

---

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

---

### User Story 11 - Importación masiva de beneficiarios (Priority: P2)

Como administrador empresarial, quiero importar beneficiarios mediante CSV o Excel.

**Why this priority**: Acelera la incorporación en empresas grandes, pero puede incorporarse
después del flujo de invitaciones y aprobaciones.

**Independent Test**: Se carga un archivo, se obtiene una vista previa con errores y
duplicados y, al confirmar, se crean las invitaciones o membresías sin duplicar cuentas.

**Acceptance Scenarios**:

1. **Given** un archivo válido, **When** se carga, **Then** se muestra una vista previa de los
   registros antes de confirmar.
2. **Given** un archivo con columnas inválidas, filas con errores o registros duplicados,
   **When** se carga, **Then** se informa el error por fila y por motivo.
3. **Given** una vista previa, **When** el administrador confirma la importación,
   **Then** solo se importan las filas válidas, sin cuentas duplicadas y dentro de su
   institución.
4. **Given** una importación, **When** se realiza una baja masiva,
   **Then** las membresías indicadas pasan a Desactivada.

---

### Edge Cases

- Usuario con membresías en varias instituciones: usa los beneficios de cada programa según
  el estado de cada membresía.
- Membresía suspendida con cupones pendientes: los cupones se conservan en el historial pero
  se rechazan al validarse hasta que la membresía vuelva a estar Activa y el cupón no haya
  vencido.
- Cupón vencido: pasa a Vencido en la fecha de vencimiento y se rechaza al validarse.
- Canjes simultáneos: solo uno prospera.
- Cupón de otro comercio o sucursal no habilitada: se rechaza.
- Promoción suspendida o comercio inactivo: el beneficio deja de estar disponible y sus
  cupones se rechazan.
- Importaciones duplicadas: se detectan y no generan cuentas duplicadas.
- Prueba vencida: la suscripción pasa a Vencida y se bloquea el acceso a beneficios.
- Cambios de cantidad de empleados o de tarifas: solo afectan a períodos no cerrados.
- Fallo de conexión durante el canje o reintentos de solicitud: no existe canje sin
  conexión; sin conexión el canje no se registra y el operador debe reintentar cuando vuelva.
  Al reintentarse, la operación se aplica una sola vez o no se aplica; nunca se generan
  cupones ni canjes duplicados.
- Operador sin autorización: se le niega la validación.
- Beneficio con cupos agotados: no permite generar nuevos cupones.
- Cupón vencido o cancelado con límite de canjes alcanzado: no libera un lugar del límite.
- Identificadores de otra institución enviados por un usuario: se rechazan.
- Formulario de solicitud con datos inválidos: no se registra y se indican los errores.
- Enlace de afiliación divulgado: por sí solo no concede acceso; siempre requiere aprobación.

## Requirements *(mandatory)*

### Functional Requirements

**Landing pública y contenido**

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

**Cuentas y acceso**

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

**Beneficiarios**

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
- **FR-023**: El sistema MUST importar beneficiarios desde archivos CSV y Excel con vista
  previa, validación de columnas y registros, detección de duplicados, errores por fila,
  confirmación previa y altas y bajas masivas.
- **FR-024**: El sistema MUST NOT crear cuentas duplicadas para un mismo usuario.

**Comercios y beneficios**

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

**Catálogo del beneficiario**

- **FR-033**: El portal del beneficiario MUST mostrar inicio (saludo, estado de membresía,
  buscador, categorías, destacados, comercios aliados, novedades), catálogo con filtros por
  categoría, comercio, ciudad, tipo de beneficio y disponibilidad, y detalle de comercio y de
  beneficio.
- **FR-034**: El sistema MUST NOT mostrar promociones vencidas o suspendidas como disponibles.
- **FR-035**: El portal MUST incluir la navegación móvil Inicio, Beneficios, Mis cupones,
  Favoritos y Perfil, y MUST permitir marcar beneficios como favoritos.
- **FR-036**: El perfil del beneficiario MUST mostrar sus datos, instituciones asociadas, estado
  de membresías, historial de beneficios y ahorro acumulado verificable.

**Cupones y canjes**

- **FR-037**: Al solicitar Obtener beneficio, el sistema MUST verificar autenticación, membresía
  activa, acceso al beneficio, vigencia, disponibilidad (cupos, días y horarios) y límites de
  utilización antes de generar el cupón. "Acceso al beneficio" significa que la membresía
  activa pertenece a una institución con suscripción habilitada; todos los beneficiarios de
  todas las instituciones ven los mismos beneficios, sin exclusividad por empresa o programa.
- Q: ¿Todo beneficio creado por un comercio debe ser aprobado por Club Más antes de publicarse, o solo algunos? → A: Siempre requiere aprobación de Club Más.
- Q: Cuando el operador se queda sin internet, ¿se rechaza el canje hasta que vuelva la conexión o se permite canjear sin conexión? → A: Se requiere conexión; no hay canje sin conexión.
- Q: Los límites de canjes por beneficiario y por día, ¿se cuentan al generar el cupón o al confirmar el canje? → A: Se cuentan al generar el cupón.
- **FR-038**: Cada cupón MUST tener un identificador único, difícil de predecir, un código QR y
  un código alfanumérico alternativo, con fecha de generación y de vencimiento.
- **FR-039**: El contenido del QR MUST NOT incluir información personal del beneficiario.
- **FR-040**: La vigencia predeterminada del cupón MUST ser de 48 horas, configurable por
  beneficio.
- **FR-041**: Los cupones MUST tener los estados Generado, Utilizado, Vencido y Cancelado.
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
- **FR-047**: El sistema MUST permitir cancelar cupones generados.
- **FR-048**: El sistema MUST NOT procesar los pagos de las compras en los comercios.

**Suscripciones y facturación**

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

**Paneles e informes**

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

**Aislamiento, notificaciones y auditoría**

- **FR-063**: El sistema MUST restringir toda operación protegida a los datos de la institución
  o comercio del usuario, validando en el servidor cualquier identificador recibido.
- **FR-064**: El sistema MUST enviar notificaciones transaccionales por correo para invitación
  de beneficiarios, verificación de correo, recuperación de contraseña, aprobación de
  membresía, afiliación empresarial, incorporación de comercio, próximo vencimiento de prueba,
  suscripción próxima a vencer y confirmación de operaciones relevantes.
- **FR-065**: El sistema MUST NOT enviar comunicaciones comerciales no autorizadas.
- **FR-066**: El sistema MUST mantener un registro de auditoría de las operaciones sensibles
  (cambios de roles y permisos, membresías, beneficios, suscripciones, tarifas, facturación y
  pagos, y aprobaciones de solicitudes).
- **FR-067**: Los registros y mensajes de error MUST NOT exponer datos personales.
- **FR-068**: El sistema MUST incluir datos de demostración claramente identificados como
  ficticios; Hospicenter y Cooperativa Nazareth MUST NOT figurar como clientes ni aparecer en
  el sitio público mientras no confirmen su afiliación.

### Key Entities

- **User**: cuenta de una persona; datos personales mínimos, correo verificado, estado.
- **Role / Permission**: rol por contexto (plataforma, institución, comercio) y permisos
  asociados.
- **Organization**: empresa, institución o programa que contrata los beneficios.
- **BenefitProgram**: programa de beneficios de una organización (empleados, clientes, socios)
  con su configuración comercial.
- **OrganizationMembership**: vínculo de un usuario con un programa; estado de la membresía.
- **Merchant / MerchantBranch**: comercio aliado y sus sucursales (ubicación, ciudad,
  horarios, estado).
- **MerchantMembership**: vínculo de un usuario con un comercio como administrador u operador.
- **Category**: categoría del catálogo (Automotor, Gastronomía, etc.).
- **Benefit**: beneficio publicado por un comercio; tipo, precios, condiciones, vigencia,
  límites, sucursales habilitadas, estado y aprobación.
- **Coupon**: cupón generado; identificador, códigos, fechas, estado, beneficio y membresía.
- **Redemption**: canje confirmado; operador, sucursal, fecha y hora, descuento aplicado.
- **Invitation / EnrollmentRequest**: invitación enviada y solicitud de acceso pendiente.
- **Subscription**: suscripción de una organización; estado, fechas de prueba y aceptación.
- **PricingPlan**: tarifa aplicable a una empresa o programa, con vigencia.
- **BillingPeriod / BillingRecord / Payment**: período de facturación, registro interno de
  facturación del período y pagos registrados.
- **CommercialLead**: solicitud de demo o afiliación de una empresa o comercio.
- **Notification**: notificación transaccional enviada.
- **AuditLog**: registro de operaciones sensibles.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Un usuario autenticado con membresía activa genera un cupón en menos de 30
  segundos desde que abre el beneficio hasta que ve el cupón.
- **SC-002**: Un operador valida un cupón en menos de 10 segundos bajo condiciones normales.
- **SC-003**: El 100% de los intentos de reutilización o de canje simultáneo de un mismo cupón
  terminan en un único canje registrado.
- **SC-004**: En el 100% de las pruebas de aislamiento, un usuario no puede consultar ni
  modificar datos de una institución o comercio ajeno.
- **SC-005**: Los importes de facturación calculados coinciden con cantidad de empleados
  habilitados por tarifa en el 100% de los casos probados, incluidos cambios de plantilla y de
  tarifa entre períodos.
- **SC-006**: En un navegador móvil y en uno de escritorio, sin aplicación nativa, cada uno de los
  flujos de `quickstart.md` (V1 a V8) se completa sin errores de visualización ni de interacción.
- **SC-007**: El sistema soporta al menos 500 beneficiarios y 20 canjes por minuto sin degradar
  los tiempos de SC-001 y SC-002.
- **SC-008**: Un comercio y un beneficio nuevos se incorporan desde la administración sin
  modificar el producto en el 100% de los casos.
- **SC-009**: Al menos dos empresas piloto y SERINSMAQ LAVADERO quedan incorporadas y
  operando con cupones canjeados durante la etapa inicial.
- **SC-010**: La utilización y el ahorro por institución se miden y coinciden con los canjes
  confirmados en el 100% de las verificaciones.
- **SC-011**: Las páginas públicas obtienen calificación de rendimiento móvil buena en la
  herramienta de medición de Google en condiciones normales de red.

## Assumptions

- Términos uniformes: «organización» es la empresa, institución, cooperativa o programa que
  contrata los beneficios (se evita usar «empresa» o «institución» como sinónimos técnicos);
  «beneficiario habilitado» o «empleado habilitado» significa una membresía con estado Activa;
  «comercio» es el negocio aliado. Cada historia de usuario de esta especificación se implementa
  como una funcionalidad independiente de Spec Kit, con su propia especificación, plan, tareas,
  rama y worktree; este documento es la especificación del producto que las agrupa.
- Idioma español, moneda guaraní (Gs.) y zona horaria America/Asuncion para todas las fechas,
  horarios y vencimientos.
- La afiliación, la mensualidad y las comisiones a los comercios son gratuitas durante la
  etapa inicial; cada comercio financia sus descuentos y cobra directamente al beneficiario.
- La importación masiva (US-11) puede entregarse después del flujo de invitaciones y
  aprobaciones.
- La verificación de la cámara para escanear QR requiere una conexión segura (HTTPS), que se
  considera disponible.
- El beneficio de SERINSMAQ LAVADERO (10%) es una propuesta: se publica solo cuando sus
  condiciones sean aprobadas.
- Los textos de términos y condiciones, política de privacidad y preguntas frecuentes, así
  como los datos de contacto y redes sociales del pie de página, serán suministrados por
  responsables del proyecto antes de la publicación.
- Los datos de demostración se identifican como ficticios y no se mezclan con datos reales.
- Los informes empresariales usan datos agregados; el detalle de consumo por persona no se
  muestra salvo necesidad autorizada.
- Cada historia (US-01 a US-11) se especifica, planifica e implementa como funcionalidad
  independiente, con su propia rama y Git Worktree dentro de .worktrees/, conforme a la
  constitución del proyecto. Esta especificación describe el producto completo y actúa como
  referencia para esas funcionalidades.
