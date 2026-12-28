# Contracts: Commercial Billing Lifecycle

Contratos de dominio y HTTP propuestos; **ninguno implementado todavía**. Las operaciones que dependan de una regla `pending` responden con bloqueo controlado o dejan el período en `pending_review`; nunca cobran por una regla no aprobada.

## Principios comunes

- Tenant derivado del contexto autenticado; nunca de un identificador enviado por el cliente.
- Importes enteros PYG; snapshots inmutables de condiciones y reglas aplicadas.
- Idempotencia por `idempotency_key` en cierres, pagos, ajustes, eventos y exportaciones.
- Auditoría vía `tenancy.Write` sin PII innecesaria.
- Comprobantes internos: `is_internal=true`, `fiscal_document_status=not_applicable_internal`; leyenda visible "comprobante interno no fiscal".
- Sin modificación de precios aprobados ni activación de reglas pendientes.

## Reglas configurables

`GET /admin/billing/rules` devuelve reglas con `status` (`approved|pending`) y su valor no operativo si están pendientes.

`POST /admin/billing/rules` (propietario/admin autorizado) crea nueva versión solo con aprobación explícita; una regla `pending` no puede pasar a `approved` sin `approved_by`, `approved_at` y `source_ref`.

## Suscripción y prueba

- `POST /admin/subscriptions/{organization}/trial`: inicia prueba exactamente 30 días; idempotente si ya está en prueba.
- Al vencer la prueba sin aceptación comercial, el sistema la marca vencida/suspendida sin crear período pago ni cargo.
- `POST /admin/subscriptions/{organization}/accept`: exige aceptación expresa, registra `commercial_acceptance_at`, snapshot de condiciones, `contract_started_on`/`contract_ends_on` y primer período pago completo según anclaje aprobado. Sin cobro retroactivo ni prorrateo.
- `POST /organization/subscription/cancel`: registra `cancellation_requested_at` y `cancellation_effective_on` al final del período contratado; mantiene acceso hasta esa fecha; no crea cargos futuros.

## Plazas y colaboradores

- `POST /organization/slots` y `POST /organization/slots/{slot}/assign`: crean plaza/asignación con fecha efectiva y motivo (`new|replacement|reactivation|transfer|migration`).
- `POST /organization/slots/{slot}/release` y `POST /organization/slots/{slot}/unassign`: cierran asignación/plaza sin borrar historial.
- Reemplazo dentro del mismo período: misma plaza, nueva asignación vinculada con `replaced_assignment_id`; el cargo o no cargo depende de `replacement_charge_mode` aprobado.
- Si la regla de altas (`additional_charge_mode`) está `pending`, el cierre del período queda `pending_review` y no emite cargo definitivo.

## Períodos y cierre

- `OpenPeriod` usa `billing_anchor` aprobado (`day_1` por defecto; `anniversary` solo si está `approved`).
- `POST /admin/billing/periods/{period}/close`: transacción con `LockForUpdate`, idempotente, reconstruye plazas/asignaciones efectivas, resuelve condiciones protegidas y reglas aprobadas, calcula neto/IVA/total, guarda snapshots y emite `BillingRecord` interno. Si falta regla aprobada o hay ambigüedad, deja `pending_review` sin emitir importe definitivo.
- Un período `closed` y un registro `issued` son inmutables; reenvíos devuelven el registro existente.

## Contrato anual y complementario

- Suscripción anual: período único de 12 meses pagado anticipadamente; descuento 10% aprobado sobre mínimo y adicionales; protección 12 meses.
- Nuevas plazas durante el contrato: si `annual_complement_mode` está aprobado, emite `BillingRecord` `annual_complement` por meses restantes incluyendo mes de activación, con descuento anual y IVA configurado; vínculo `source_record_id` al período/registro anual. No duplica mínimo.
- Bajas voluntarias: sin devolución automática solo si la regla jurídica está aprobada; hasta entonces no ejecutar devolución ni prometerla.

## Pagos, conciliación y ajustes

- `POST /admin/billing/{record}/payments`: registra pago con `idempotency_key`; no modifica el registro. Estados derivados: pendiente/parcial/pagado según suma conciliada.
- `POST /admin/billing/payments/{payment}/reconcile` y `.../reverse`: concilian o revierten con auditoría, sin borrar historial.
- Diferencias: crear `BillingAdjustment` (`credit|debit|correction`) con importes neto/IVA/total y aprobación; nunca editar el registro cerrado.
- Reactivación tras pago: no duplica cargo de período ya pagado; registra evento de ciclo.

## Exportación contable

- `POST /admin/billing/exports`: solo admin de plataforma; requiere `organization_id`; filtros opcionales (`from`, `to`, `record_kind`, `fiscal_document_status`); responde `201` con `id`, `sha256`, `row_count`, `download_token` (una vez), `expires_at`; audita `billing.export.created`.
- `GET /admin/billing/exports/{id}/download?token=...`: mismo administrador, token de un solo uso (hash en base), vigencia, checksum verificable; cada fila incluye `is_internal=true` y estado fiscal no fiscal mientras SIFEN esté pendiente.
- Aislamiento estricto por organización; intentos cruzados devuelven 403/404 y se auditan.

## Errores

- `403` sin rol/tenant o intento cruzado.
- `404` recurso de otro tenant/inexistente.
- `409` transición inválida, período cerrado o conflicto de idempotencia.
- `422` datos inválidos o regla pendiente que bloquea emisión definitiva (con detalle de regla).
