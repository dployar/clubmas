# Research: Piloto corporativo en Paraguay

## Decision 1: Inicio de la prueba

- **Decision**: La prueba de 30 días comienza cuando el administrador ejecuta la acción de
  habilitación en el panel de suscripciones. Se conservan `trial_started_at` y `trial_ends_at`
  en la suscripción.
- **Rationale**: Es un evento explícito, auditable y no depende de que un empleado entre o
  canjee. Ya existe `billing.EnableTrial` y la ruta `admin.subscriptions.trial`.
- **Alternatives considered**: Primer login del empleado o primera membresía activa: dependen
  del comportamiento del cliente y hacen impredecible el vencimiento.

## Decision 2: Cupones existentes al vencer la prueba

- **Decision**: Al vencer sin aceptación se bloquean el catálogo privado y la emisión de nuevos
  cupones. Los cupones emitidos antes del vencimiento siguen canjeables hasta su fecha de
  expiración.
- **Rationale**: Evita que un empleado pierda un cupón ya generado y no requiere tocar la
  transacción de canje, que ya valida estado del cupón, membresía, comercio y sucursal.
- **Alternatives considered**: Bloquear todo canje: castiga al empleado y al comercio por una
  decisión comercial de la empresa. Bloquear solo emisión sin controlar catálogo: deja acceso
  privado gratuito indefinido.

## Decision 3: Resolución de acceso con múltiples instituciones

- **Decision**: Un servicio de acceso recorre las membresías activas del usuario (por email) y
  autoriza si al menos una pertenece a una institución con suscripción habilitada. La emisión
  usa la primera membresía habilitada por `id`, no la primera membresía a secas.
- **Rationale**: Cumple la regla de que una membresía habilitada en otra institución conserva
  el acceso y evita que un orden arbitrario elija una institución vencida.
- **Alternatives considered**: Tomar la primera membresía y bloquear: viola el requisito.
  Autorizar si alguna está activa sin mirar suscripción: deja pasar pruebas vencidas.

## Decision 4: Primer período pago y no prorrateo

- **Decision**: Al registrar la aceptación se calcula y guarda
  `billing_starts_on`: el primer día de corte que sea igual o posterior al fin de la prueba
  cuando la aceptación es temprana; si la aceptación es tardía, el siguiente corte estrictamente
  posterior a la aceptación. `CloseDuePeriods` no genera registros para períodos que terminan
  antes de esa fecha.
- **Rationale**: El período pago es completo y no hay cobro retroactivo; el campo persistido
  hace el cálculo reproducible y auditable.
- **Alternatives considered**: Calcularlo en cada cierre desde `trial_ends_at`: se vuelve
  ambiguo si cambia el día de corte o si la aceptación es tardía.

## Decision 5: Desglose por programa en el registro de facturación

- **Decision**: Agregar una columna JSON `line_items` a `billing_records` con líneas
  `{benefit_program_id, kind, billable_members, price_per_member, subtotal}`; se conservan
  `billable_members`, `price_per_member` (tarifa de referencia) y `amount` como totales.
- **Rationale**: El registro es una foto inmutable y se lee junto con el total; JSON evita
  múltiples joins y escrituras parciales. PostgreSQL puede consultar el JSON si hace falta.
- **Alternatives considered**: Tabla hija `billing_record_lines`: más relacional pero agrega
  transacción, constraints y joins para un dato que nunca se edita línea por línea.

## Decision 6: Idempotencia del cierre

- **Decision**: Agregar `UNIQUE(billing_period_id)` a `billing_records` y mantener el
  `LockForUpdate` del período. Si el registro ya existe, el cierre lo devuelve sin recalcular.
- **Rationale**: La garantía debe ser de base de datos, no solo de una consulta previa; cubre
  reintentos y concurrencia.
- **Alternatives considered**: Solo verificar por consulta: dos cierres concurrentes pueden duplicar.

## Decision 7: Cierre atrasado pendiente de revisión

- **Decision**: El cierre intenta reconstruir las membresías activas al corte usando los
  timestamps de estado (`activated_at`, `suspended_at`, `deactivated_at`). Si falta información
  o el estado es ambiguo, crea el registro con `status = pending_review`, sin importe definitivo,
  y el administrador confirma manualmente el importe reconstruido desde una nueva ruta
  `POST /admin/billing/{record}/confirm`, dejando `confirmed_by`, `confirmed_at` y una nota.
- **Rationale**: Es auditable, no usa el padrón actual y permite cerrar el período sin inventar
  datos.
- **Alternatives considered**: Calcular con el padrón actual: prohibido por la spec. Descartar
  el período: pierde trazabilidad de cobro.

## Decision 8: Estado de pago

- **Decision**: El estado se deriva de la suma de pagos del registro: `paid` si la suma es
  mayor o igual al importe, `partial` si hay pagos menores y `pending` si no hay pagos. Se
  admiten varios pagos por registro.
- **Rationale**: No hay un campo que pueda quedar desincronizado; refleja exactamente la
  realidad de los pagos.
- **Alternatives considered**: Guardar un estado editable por el administrador: riesgo de marcar
  pagado sin respaldo.

## Decision 9: Prioridad de tarifas

- **Decision**: Reutilizar `billing.PricePerMember` con su orden de especificidad vigente:
  empresa + programa > empresa general > programa global > tarifa inicial. Se documenta y se
  agrega prueba con una empresa que tiene tarifa general y particular.
- **Rationale**: La clarificación pidió que la tarifa particular del programa prevalezca; el
  algoritmo actual ya puntúa más alto la combinación empresa + programa.

## Decision 10: Carga inicial en producción

- **Decision**: Al inicio de los seeders `database` y `demo`, si
  `config.From(ctx).App.Env == config.Production`, se omite la ejecución. El seeder de roles
  sigue corriendo.
- **Rationale**: Es el entorno real de la aplicación y evita cuentas demo verificadas en producción.
- **Alternatives considered**: Un flag de comando: se puede olvidar y no protege por defecto.

## Decision 11: Menú de comercio según rol

- **Decision**: Exponer en los props Inertia del portal de comercio las capacidades del usuario
  (por ejemplo `can_manage_benefits`, `can_redeem_coupons`) resueltas en el servidor desde sus
  roles de tenencia; el layout filtra los ítems con esos flags. Los middlewares y políticas
  siguen siendo la autorización real.
- **Rationale**: Cumple que el menú ofrezca solo acciones del rol sin crear una segunda fuente
  de autorización en el cliente.

## Decision 12: Verificación responsive

- **Decision**: Verificar 375, 768, 1023 y 1024 px con Playwright sobre el servidor de
  desarrollo, guardando capturas como evidencia. No se agrega Playwright como dependencia del
  proyecto en este piloto.
- **Rationale**: El repositorio no tiene un runner E2E de frontend y la constitución pide evitar
  dependencias innecesarias; la verificación visual es parte de la aceptación del piloto.
- **Alternatives considered**: Incorporar Playwright Test al proyecto: útil, pero fuera del
  alcance mínimo y requiere infraestructura adicional.
