# Validación de cupones en el comercio

Cómo el comercio valida un cupón y cómo el empleado obtiene su voucher.

## Flujo

1. El empleado genera un cupón en `/app/coupons/{id}`. El QR contiene una URL opaca a
   `/merchant/coupons/{uuid}` (sin datos personales ni el código).
2. El comercio escanea el QR desde su PWA o ingresa el código en `/merchant/coupons`.
3. La pantalla de validación muestra empleado, WhatsApp (si lo cargó), empresa, servicio,
   precio final y ahorro.
4. El operador elige la sucursal y confirma. El canje es atómico e idempotente.
5. El empleado descarga el voucher PDF (ticket de 80 mm) desde el detalle del cupón.

## Reglas

- El cupón debe estar vigente, la membresía activa y la empresa con suscripción habilitada.
- Solo un operador autorizado del comercio puede confirmar.
- Se revalidan stock y límites por empleado (mensual y diario) al canjear.
- Cada canje registra operador, sucursal, fecha, ahorro y precio final cobrado.
- El WhatsApp no aparece en el QR ni en el voucher.

## Límites por defecto (configurables por beneficio)

1 cupón activo · 2 canjes/mes · 1 canje/día · vigencia 48 h · stock opcional · sin acumulación.

## Paginación

Los listados de cupones, catálogo, miembros, comercios y solicitudes usan cursor con
20 ítems por página y controles “Anterior / Siguiente”.

## Invitaciones

Las invitaciones usan URL + token con vencimiento (7 días). Si expiran, la página de
registro informa el motivo y la empresa puede reenviarlas desde su panel.
