# Contratos de rutas: Piloto corporativo en Paraguay

Todas las rutas son web con sesión, CSRF, validación de servidor e Inertia. `{id}` es un
identificador numérico validado por route binding.

## Administración

### `GET /admin/subscriptions`

- **Acceso**: superadministrador.
- **Respuesta**: Inertia `Admin/Subscriptions/Form` con `rows` (organización, suscripción,
  estado efectivo, habilitada) y `plans`.
- **Cambios del piloto**: cada fila incluye tarifa acordada e inicio del primer período pago.

### `POST /admin/subscriptions/{organization}/trial`

- **Acceso**: superadministrador.
- **Cuerpo**: vacío.
- **Efecto**: inicia la prueba de 30 días desde ahora (`trial_started_at`, `trial_ends_at`).
- **Respuesta**: `302` a `admin.subscriptions`; `409` si la transición no es válida.

### `POST /admin/subscriptions/{organization}/accept`

- **Acceso**: superadministrador.
- **Cuerpo**: vacío.
- **Efecto**: registra `commercial_acceptance_at`, `accepted_by`,
  `accepted_price_per_member` (tarifa vigente al aceptar) y `billing_starts_on` (primer corte
  igual o posterior al fin de la prueba, o el siguiente corte si la aceptación es tardía).
- **Respuesta**: `302`; `409` si no hay prueba o aceptación pendiente.

### `POST /admin/subscriptions/{organization}/suspend` · `/cancel`

- **Acceso**: superadministrador.
- **Efecto**: transiciones existentes; no recalculan períodos cerrados.

### `POST /admin/subscriptions/{organization}/pricing`

- **Acceso**: superadministrador.
- **Cuerpo**: `price_per_member` (entero ≥ 1), `benefit_program_kind` (opcional).
- **Efecto**: crea una tarifa vigente desde ahora.

### `GET /admin/billing`

- **Acceso**: superadministrador.
- **Respuesta**: Inertia `Admin/Billing/Index` con `records`, cada uno con período,
  organización, líneas por programa (`line_items`), `status`, importe y `payments`.

### `POST /admin/billing/{record}/payments`

- **Acceso**: superadministrador.
- **Cuerpo**:
  ```json
  {"amount": 100000, "paid_on": "2026-12-12", "method": "transfer", "receipt_path": "comprobantes/demo.pdf", "reference": "TRF-001"}
  ```
- **Validación**: `amount ≥ 1`, fecha válida, `method ∈ {transfer, cash, other}`,
  `receipt_path` y `reference` ≤ 255.
- **Efecto**: agrega un pago; el estado del registro se deriva de la suma de pagos.
- **Respuesta**: `302` a `admin.billing`.

### `POST /admin/billing/{record}/confirm` *(nueva)*

- **Acceso**: superadministrador.
- **Cuerpo**: `amount` (entero ≥ 0), `note` (opcional, ≤ 500).
- **Precondición**: el registro y su período están en `pending_review`.
- **Efecto**: guarda el importe confirmado, `confirmed_by`, `confirmed_at`, `review_note`, marca el
  registro como `issued` y el período como `closed`.
- **Respuesta**: `302` a `admin.billing`; `409` si el registro no está pendiente.
- **Prohibido**: recalcular desde el padrón actual.

## Empresa

### `GET /organization/subscription`

- **Acceso**: usuario con rol de organización.
- **Respuesta**: Inertia con estado de suscripción, habilitación, importes de facturación y
  estado de pago por registro. Solo lectura para la empresa.

## Beneficiario

### Rutas de catálogo

`GET /app`, `/app/benefits`, `/app/benefits/{benefit}`, `/app/favorites`,
`/app/merchants/{merchant}` y `POST /app/benefits/{benefit}/claim`.

- **Acceso**: membresía activa **y** al menos una institución con suscripción habilitada.
- **Sin acceso**: se muestra un aviso de acceso suspendido; la emisión responde con error de
  suscripción inactiva. No se revela el catálogo privado.
- **Excepción**: un cupón ya emitido se consulta y canjea desde `/app/coupons*` hasta expirar.

### `GET /app/coupons` · `/app/coupons/{coupon}` · `POST /app/coupons/{coupon}/cancel`

- **Acceso**: membresía activa (sin exigir suscripción habilitada) para ver y cancelar cupones
  existentes.

### `GET /app/profile` · `PUT /app/profile` · `PUT /app/profile/password`

- **Acceso**: membresía activa; no dependen del estado de la suscripción.

## Comercio

### `GET /merchant`

- **Acceso**: usuario con rol en un comercio.
- **Respuesta**: menú filtrado por capacidades del rol (`can_manage_benefits`,
  `can_redeem_coupons`, `can_manage_branches`), resueltas en el servidor.

### `POST /merchant/coupons/validate` · `/redeem`

- **Acceso**: operador autorizado del comercio y sucursal.
- **Efecto**: sin cambios; sigue validando cupón, expiración, membresía, comercio y sucursal. Un
  cupón emitido durante la prueba vencida se puede canjear hasta expirar.

## Autenticación

### `POST /logout`

- **Acceso**: autenticado.
- **Respuesta**: `302` a `/` (portada pública) y sesión cerrada.
- **Enlace de marca**: todos los layouts apuntan a `/`.

## Carga de datos

### `db:seed`

- **Entorno producción** (`APP_ENV=production`): no se ejecutan los seeders `database` ni `demo`;
  sí `roles`.
- **Otros entornos**: comportamiento actual.
- **Respuesta**: sin error; los seeders omitidos no crean ni verifican cuentas demo.
