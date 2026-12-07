# Contrato del cupón: generación, código, QR y canje

**Fecha**: 2026-12-06
**Spec**: [spec.md](spec.md) (FR-037 a FR-047) · **Modelo**: [data-model.md](data-model.md)

## Generación

Entrada: beneficiario autenticado, `{benefit}` en la ruta.

El servidor comprueba, en este orden, y rechaza con mensaje claro sin crear nada si falla alguna:

1. Sesión iniciada y correo verificado.
2. Membresía `active` de ese beneficiario.
3. Suscripción de la institución en `trialing` o `active`.
4. Beneficio disponible: `published`, dentro de vigencia, dentro de días y horarios (hora de
   America/Asuncion), comercio `active`.
5. Cupos: cupones generados y no cancelados < `stock`, cuando `stock` no es nulo.
6. Límites por beneficiario y por día, contados sobre cupones generados (ver aclaración de la
   spec: se descuentan al generarse y no se devuelven).

Resultado: `coupons` con `status = generated`, `generated_at = ahora`, `expires_at = ahora +
coupon_valid_hours`.

## Código alfanumérico

- Alfabeto: `ABCDEFGHJKMNPQRSTUVWXYZ23456789` (sin I, L, O, 0 ni 1).
- Formato: 16 caracteres en cuatro grupos de cuatro: `ABCD-EFGH-JKLM-NPQR`.
- Origen: generador criptográfico del sistema.
- Almacenamiento: cifrado en `code_encrypted`; búsqueda por `code_hash = SHA-256(código
  normalizado)`, donde normalizado = mayúsculas sin guiones.
- La entrada del operador se normaliza igual antes de buscar.

## Contenido del QR

Texto plano: `CLUBMAS-1:<código sin guiones>`.

Ejemplo: `CLUBMAS-1:ABCDEFGHJKMNPQR`.

No incluye nombres, correos, identificadores de usuario ni de institución. La imagen se sirve en
`GET /app/cupones/{coupon}/qr` solo al dueño del cupón.

## Validación (consulta)

`POST /comercio/cupones/validar` con `code`. El operador debe tener rol en el comercio.

Respuesta válida (200):

```json
{
  "valid": true,
  "benefit": { "title": "Ducha y aspirado para autos", "merchant": "SERINSMAQ LAVADERO" },
  "discount": { "type": "percentage", "value": 10, "regularPrice": 80000, "finalPrice": 72000, "saved": 80000 },
  "branches": ["Av. Ejemplo 123, Asunción"],
  "expiresAt": "2026-12-08T10:30:00-03:00",
  "conditions": "Presentar el código antes de pagar."
}
```

Respuesta inválida (200 con `valid: false`) o no encontrada (404):

```json
{ "valid": false, "reason": "expired" }
```

`reason` ∈ `not_found`, `used`, `expired`, `cancelled`, `wrong_merchant`, `wrong_branch`,
`membership_inactive`, `benefit_unavailable`, `merchant_inactive`.

La consulta no modifica nada.

## Confirmación del canje

`POST /comercio/cupones/canjear` con `code` y `branch_id` (sucursal del operador).

1. Transacción con `LockForUpdate` sobre el cupón.
2. Se repiten todas las validaciones (el estado pudo cambiar desde la consulta).
3. Actualización condicionada: `status` pasa de `generated` a `used` solo si la fila sigue en
   `generated` y no venció. Si no se modificó ninguna fila → 422 `used` o `expired`.
4. Se crea `redemptions` (única por `coupon_id`) con operador, sucursal, fecha y `amount_saved`.
5. Se escribe el registro de auditoría en la misma transacción.

Dos confirmaciones simultáneas del mismo cupón producen exactamente un canje y un 422.

La pantalla del operador muestra: beneficio, descuento a aplicar, precio final y confirmación con
fecha y hora. El cobro lo hace el comercio directamente; Club Más no interviene.
