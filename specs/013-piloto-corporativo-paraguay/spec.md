# Feature Specification: Piloto corporativo en Paraguay

**Feature Branch**: `013-piloto-corporativo-paraguay`

**Created**: 2026-12-12

**Status**: Implemented | **Approved by**: mnsh | **Date**: 2026-12-12

**Input**: Borrador de Plan para `speckit.specify`: lanzar un piloto de beneficios para empleados y verificar el flujo completo desde el primer canje hasta el cobro de la primera mensualidad.

Se apoya en la constitución del proyecto y en las especificaciones de autenticación
(`002-autenticacion`), catálogo (`003-comercios-beneficios`, `005-explorar-beneficios`),
canje (`006-obtener-cupon`, `007-canjear-cupon`) y facturación
(`009-suscripciones-facturacion`, `010-informes`).

## Clarifications

### Session 2026-12-12

- Q: ¿Qué evento debe marcar el inicio de los 30 días de prueba de una empresa? → A: El administrador inicia la prueba desde el panel de suscripciones.
- Q: Si la prueba vence sin aceptación, ¿qué pasa con los cupones que los empleados ya generaron? → A: Los cupones emitidos antes del vencimiento siguen canjeables hasta su fecha de expiración; solo se bloquean el catálogo privado y la emisión de nuevos cupones.
- Q: Cuando un cierre atrasado queda pendiente de revisión, ¿cómo debe resolverse? → A: El administrador revisa los datos históricos disponibles y confirma manualmente el importe reconstruido antes de registrarlo.
- Q: ¿Cuándo se considera pagado un registro de facturación? → A: Cuando la suma de todos sus pagos alcanza o supera el importe total; se admiten pagos parciales sucesivos.
- Q: Si una empresa tiene tarifa general y una tarifa particular para un programa, ¿cuál se aplica a una membresía de ese programa? → A: La tarifa particular del programa prevalece; la general solo aplica cuando no hay tarifa particular.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Usar el club y canjear desde el celular (Priority: P1)

Como empleado quiero encontrar una oferta, generar un cupón y usarlo en caja; como operador
de comercio quiero validarlo desde mi panel.

**Why this priority**: Es el corazón del piloto: sin un canje real no hay uso que mostrar a la
empresa ni base para cobrar la primera mensualidad.

**Independent Test**: Con un empleado habilitado se recorren las cinco secciones del club en
móvil, tablet y escritorio, se genera un cupón y un operador de comercio lo valida y canjea.

**Acceptance Scenarios**:

1. **Given** un empleado habilitado, **When** navega en móvil, tablet o escritorio, **Then** puede llegar a Inicio, Beneficios, Mis cupones, Favoritos y Perfil, verificado a 375, 768, 1023 y 1024 px.
2. **Given** un operador de comercio, **When** abre su panel, **Then** puede validar y canjear cupones; el menú ofrece solo las acciones de su rol y el servidor sigue aplicando los permisos.
3. **Given** un usuario autenticado, **When** cierra sesión, **Then** llega a la portada pública; el enlace de marca también abre la portada correctamente.
4. **Given** un entorno de producción, **When** se ejecuta la carga de datos iniciales, **Then** no se crean ni se verifican cuentas de demostración.

---

### User Story 2 - Pasar de prueba a suscripción paga (Priority: P1)

Como responsable de Club Más quiero habilitar la prueba, mostrar su resultado a la empresa y
registrar su aceptación antes del primer período que se cobra.

**Why this priority**: Define cuándo empieza a generarse ingreso y evita cobros sorpresivos o
retroactivos durante el piloto.

**Independent Test**: Se inicia una prueba, se registra la aceptación de la empresa y se
comprueba que el acceso gratuito dura hasta el primer corte aplicable y que luego comienza un
período pago completo.

**Acceptance Scenarios**:

1. **Given** una empresa en el piloto, **When** el panel inicia la prueba, registra la aceptación, suspende o cancela, **Then** cada acción usa las rutas vigentes y la aceptación conserva quién la registró, cuándo, qué tarifa se acordó y la fecha de inicio del primer período pago.
2. **Given** una empresa que acepta antes del vencimiento, **When** llega el primer corte que coincide con el fin de la prueba o es posterior, **Then** conserva el acceso gratuito hasta ese corte y allí empieza el primer período pago completo, sin prorrateo.
3. **Given** una prueba vencida sin aceptación, **When** la empresa intenta usar el club, **Then** se bloquean el catálogo privado, la emisión y el canje para esa institución.
4. **Given** una empresa que acepta después del vencimiento, **When** se registra la aceptación, **Then** el acceso pago comienza en el siguiente corte y no hay cobro retroactivo.
5. **Given** un empleado con membresía habilitada en otra institución, **When** una de sus instituciones queda bloqueada, **Then** conserva el acceso por la membresía habilitada de la otra.

---

### User Story 3 - Cerrar el período y registrar el pago (Priority: P1)

Como administrador quiero saber cuánto debe cada empresa y poder explicar el importe.

**Why this priority**: Cierra el ciclo del piloto: convierte el uso en un importe trazable y en
un pago registrado.

**Independent Test**: Se cierra un período con membresías activas al corte, se obtiene un
registro con cantidades, tarifas y total, y se registra la transferencia con fecha, importe y
referencia.

**Acceptance Scenarios**:

1. **Given** un período pago terminado, **When** se ejecuta el corte, **Then** se cuentan las membresías activas al corte, se aplica la tarifa correspondiente a cada programa y el registro interno conserva cantidades, tarifas, subtotales e importe total.
2. **Given** una empresa con prueba o días gratuitos, **When** se cierra el período, **Then** esos días quedan fuera del cobro.
3. **Given** un cierre ya ejecutado, **When** se reintenta, **Then** se conserva un solo registro.
4. **Given** un registro de facturación cerrado, **When** cambian la tarifa o las membresías después del corte, **Then** el historial queda intacto.
5. **Given** un cierre atrasado sin datos para reconstruir el importe al corte, **When** se intenta calcular, **Then** queda pendiente de revisión con el período identificado y no se toma el padrón actual.
6. **Given** una empresa con un registro emitido, **When** consulta su facturación, **Then** ve el importe y el estado de pago.
7. **Given** una transferencia recibida, **When** el administrador la registra, **Then** conserva fecha, importe y referencia.
8. **Given** un registro interno, **When** se muestra en la interfaz, **Then** se identifica como interno y no como factura tributaria.
9. **Given** una empresa con más de un programa, **When** se factura, **Then** se distingue la tarifa aplicada a cada programa.

### Edge Cases

- La aceptación se registra el mismo día del corte: debe resolverse sin ambigüedad y sin cobro doble.
- El corte cae en un día inexistente del mes (por ejemplo 31): debe aplicarse el criterio vigente del sistema de suscripciones.
- La empresa tiene varios programas de empleados: el piloto opera uno, pero la facturación debe poder separar tarifas.
- Una membresía se activa o desactiva después del corte: no debe alterar el registro ya cerrado.
- Se reintenta un cierre por error de red: no debe duplicar el registro.
- Un pago es parcial o mayor al importe: la empresa debe ver el saldo y el estado correctos, y el registro solo pasa a pagado cuando la suma de pagos alcanza el total.
- Un operador de comercio sin rol habilitado intenta canjear: el servidor debe rechazarlo aunque conozca la ruta.
- Un empleado tiene membresías en dos instituciones: el bloqueo de una no debe cerrar el acceso de la otra.
- La prueba vence con cupones ya emitidos: deben poder canjearse hasta expirar, pero no debe emitirse ninguno nuevo.
- La carga de datos iniciales corre en producción: no debe crear ni verificar cuentas demo.
- El layout se prueba a 1023 y 1024 px: no debe romperse en el límite de la navegación.

## Requirements *(mandatory)*

### Functional Requirements

**Acceso y canje**

- **FR-001**: El empleado habilitado MUST poder navegar a Inicio, Beneficios, Mis cupones, Favoritos y Perfil desde móvil, tablet y escritorio.
- **FR-002**: La interfaz MUST ser funcional a 375, 768, 1023 y 1024 px de ancho.
- **FR-003**: El operador de comercio MUST poder validar y canjear cupones desde su panel.
- **FR-004**: El menú del operador MUST ofrecer solo las acciones que su rol puede usar, y el servidor MUST volver a aplicar los permisos en cada solicitud.
- **FR-005**: Al cerrar sesión, el usuario MUST llegar a la portada pública, y el enlace de marca MUST abrir la portada pública.
- **FR-006**: La carga de datos iniciales en producción MUST NOT crear ni verificar cuentas de demostración.

**Prueba y aceptación**

- **FR-007**: El panel administrativo MUST permitir iniciar la prueba, registrar la aceptación, suspender y cancelar una suscripción usando las rutas vigentes.
- **FR-008**: La aceptación MUST conservar quién la registró, cuándo, la tarifa acordada y la fecha de inicio del primer período pago.
- **FR-009**: La prueba de la empresa MUST durar 30 días desde que el administrador la inicia en el panel y el equipo puede acceder y canjear.
- **FR-010**: Si la empresa acepta antes del vencimiento, MUST conservar el acceso gratuito hasta el primer corte que coincida con el fin de la prueba o sea posterior; ese corte MUST iniciar el primer período pago completo, sin prorrateo.
- **FR-011**: Si la prueba vence sin aceptación, el sistema MUST bloquear el catálogo privado y la emisión de cupones para esa institución; los cupones emitidos antes del vencimiento MUST seguir canjeables hasta su fecha de expiración.
- **FR-012**: Si la empresa acepta después del vencimiento, el acceso pago MUST comenzar en el siguiente corte y MUST NOT generar cobro retroactivo.
- **FR-013**: El bloqueo de una institución MUST NOT quitar el acceso que da una membresía habilitada en otra institución.
- **FR-014**: La tarifa MUST ser de Gs. 10.000 al mes por empleado con membresía activa al corte, salvo una tarifa particular acordada; con 100 empleados habilitados el cargo mensual MUST ser Gs. 1.000.000.

**Cierre y cobro**

- **FR-015**: En el corte, el sistema MUST cerrar el período pago terminado, contar las membresías activas al corte y aplicar la tarifa de cada programa, priorizando la tarifa particular del programa sobre la general.
- **FR-016**: El registro interno de facturación MUST conservar cantidades, tarifas, subtotales e importe total.
- **FR-017**: La prueba y los días gratuitos hasta el primer corte MUST quedar fuera del cobro.
- **FR-018**: Reintentar un cierre MUST conservar un solo registro.
- **FR-019**: Los cambios posteriores de tarifa o de membresía MUST NOT alterar el historial ya cerrado.
- **FR-020**: Si un cierre atrasado carece de datos para reconstruir el importe al corte, el sistema MUST dejarlo pendiente de revisión con el período identificado y MUST NOT calcularlo con el padrón actual; el administrador MUST revisar los datos históricos disponibles y confirmar manualmente el importe reconstruido antes de registrarlo.
- **FR-021**: La empresa MUST poder consultar el importe y el estado de pago de sus registros; el estado MUST marcarse como pagado cuando la suma de sus pagos alcanza o supera el importe total, y se MUST aceptar más de un pago parcial por registro.
- **FR-022**: El administrador MUST poder registrar una transferencia con fecha, importe y referencia.
- **FR-023**: La interfaz MUST identificar el registro como interno y no como factura tributaria válida.
- **FR-024**: La facturación MUST conservar la capacidad de distinguir tarifas por programa cuando una empresa tenga más de uno.
- **FR-025**: Durante el piloto, el cobro de la suscripción MUST hacerse por transferencia y el pago MUST registrarse manualmente.
- **FR-026**: El comercio MUST definir y financiar su descuento; durante el piloto MUST participar sin afiliación, mensualidad ni comisión.

### Key Entities

- **Empresa (institución)**: Organización que contrata el piloto y agrupa a sus empleados.
- **Empleado / membresía**: Vínculo entre una persona y el programa de una empresa, con estado (pendiente, activa, suspendida, desactivada, vencida) y la fecha en que rige.
- **Programa de beneficios**: Configuración de la empresa a la que pertenece una membresía; determina la tarifa aplicable.
- **Comercio**: Aliado que publica ofertas y valida cupones; puede tener sucursales y operadores.
- **Operador de comercio**: Usuario con un rol limitado a las acciones de su comercio.
- **Cupón**: Código generado por un empleado para una oferta, con estado y fecha de uso.
- **Suscripción**: Estado comercial de la empresa (pendiente, en prueba, activa, suspendida, cancelada) con día de corte y fechas de prueba.
- **Aceptación comercial**: Registro de quién aceptó, cuándo, la tarifa acordada y el inicio del primer período pago.
- **Período de facturación**: Rango de fechas que se cierra en un corte.
- **Registro de facturación**: Resultado del cierre, con miembros facturables, tarifa, subtotales, importe total, estado (emitido o pendiente de revisión) e indicador de registro interno.
- **Pago**: Transferencia registrada con fecha, importe, método y referencia o comprobante.
- **Tarifa**: Precio por miembro, general o particular por programa.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: El flujo completo habilitación → canje → aceptación → primer cierre pago → registro de transferencia se completa en un entorno de prueba sin intervención manual fuera de la aplicación.
- **SC-002**: Se cubren con pruebas el vencimiento sin aceptación, la aceptación tardía, la suspensión, los reintentos de cierre y las tarifas distintas por programa.
- **SC-003**: Las cinco secciones del club y el canje funcionan a 375, 768, 1023 y 1024 px sin pérdida de contenido ni acciones inaccesibles.
- **SC-004**: El 100% de los cierres reintentados producen un único registro de facturación por período y empresa.
- **SC-005**: El importe de un período cerrado no cambia cuando cambian después la tarifa o las membresías.
- **SC-006**: En el día 15 del piloto, cada empresa recibe un informe con empleados que canjearon, ofertas usadas, canjes, uso repetido, ahorro verificable e importe estimado.
- **SC-007**: El piloto se considera técnicamente listo cuando todos los criterios de aceptación anteriores pasan.
- **SC-008**: La señal comercial se evalúa por separado: al menos una empresa acepta pagar el precio ofrecido después de ver el uso y los comercios participantes quieren mantener sus ofertas.
- **SC-009**: Un operador de comercio no puede ejecutar una acción fuera de su rol aunque conozca la ruta, verificado con pruebas automatizadas.
- **SC-010**: Una ejecución de datos iniciales marcada como producción no deja ninguna cuenta demo creada ni verificada.

## Assumptions

- El piloto reutiliza la autenticación, el catálogo, la emisión y canje de cupones y la facturación ya especificados; esta especificación fija el comportamiento del piloto y sus reglas comerciales, no un reemplazo de esos módulos.
- Cada empresa del piloto opera un programa de empleados; la capacidad de facturar por programa se conserva para empresas con más de uno.
- El día de corte se configura en la suscripción vigente y se mantiene el criterio actual para meses sin ese día.
- La moneda es el guaraní paraguayo (Gs.) y la zona horaria de operación es America/Asuncion.
- El pago se recibe por transferencia y lo registra un administrador; no hay cobro automático ni pasarela de pago en el piloto.
- La prueba comienza cuando el administrador la inicia y el equipo de la empresa ya puede acceder y canjear.
- No hay prorrateo: el primer período pago es completo y los días gratuitos se consumen hasta el corte.
- Un operador de comercio puede pertenecer a un comercio con una o más sucursales.
- Las cuentas demo existen solo para desarrollo y prueba; producción se carga con datos reales desde el inicio.
- La revisión del día 15 y la presentación previa al vencimiento son actividades operativas del equipo de Club Más, apoyadas por los informes del sistema.
