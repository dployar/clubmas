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

`GET /admin/billing/rules` devuelve reglas tipadas (`integer_value`, `text_value`, `boolean_value`) con `status` (`approved|pending`). No se usa JSONB arbitrario. `ValidateRuleSetting` rechaza claves/valores inválidos y una regla `approved` sin `approved_by`/`approved_at`.

Defaults de diseño: `billing_anchor=contract_anniversary`, `additional_charge_mode=activation_period`, `replacement_charge_mode=reuse_paid_capacity`, `annual_additional_charge_mode=remaining_months_including_activation`. Defaults `pending` (sin efecto real): `tax_rate_percent=10`, `overdue_notice_days=10`, `overdue_suspend_days=30`.

## Suscripción y prueba

- `POST /admin/subscriptions/{organization}/trial`: inicia prueba exactamente 30 días; idempotente si ya está en prueba.
- Al vencer la prueba sin aceptación comercial, el sistema la marca vencida/suspendida sin crear período pago ni cargo.
- `POST /admin/subscriptions/{organization}/accept`: exige aceptación expresa, registra `commercial_acceptance_at`, snapshot de condiciones, `contract_started_on`/`contract_ends_on` y primer período pago completo según anclaje aprobado. Sin cobro retroactivo ni prorrateo.
- `POST /organization/subscription/cancel`: registra `cancellation_requested_at` y `cancellation_effective_on` al final del período contratado; mantiene acceso hasta esa fecha; no crea cargos futuros.

## Capacidad contratada y colaboradores

- La capacidad incluida (15) es capacidad del plan; no se crean 15 registros individuales. `Subscription.additional_capacity` guarda la capacidad adicional contratada y es reutilizable.
- `POST /organization/subscription/capacity/expand`: ampliación expresa con importe mostrado antes de confirmar; registra `CapacityChange` y actor; en contrato anual genera complemento.
- `POST /organization/subscription/capacity/reduce`: programa reducción con efecto en el siguiente período (`scheduled_additional_capacity`, `scheduled_capacity_effective_on`).
- La asignación de colaboradores usa las membresías existentes; activar una membresía controla `EnsureCapacityAvailableTx` y bloquea sobreasignación bajo concurrencia. Reemplazo dentro del período reutiliza la misma capacidad sin nuevo cargo. Una baja no reduce automáticamente la capacidad contratada.

## Períodos y cierre

- `OpenPeriod` usa `billing_anchor` aprobado (`day_1` por defecto; `anniversary` solo si está `approved`).
- `POST /admin/billing/periods/{period}/close`: transacción con `LockForUpdate`, idempotente, reconstruye plazas/asignaciones efectivas, resuelve condiciones protegidas y reglas aprobadas, calcula neto/IVA/total, guarda snapshots y emite `BillingRecord` interno. Si falta regla aprobada o hay ambigüedad, deja `pending_review` sin emitir importe definitivo.
- Un período `closed` y un registro `issued` son inmutables; reenvíos devuelven el registro existente.

## Contrato anual y complementario

- Suscripción anual: período único de 12 meses pagado anticipadamente; descuento 10% aprobado sobre mínimo y adicionales; protección 12 meses.
- Nuevas plazas durante el contrato: si `annual_complement_mode` está aprobado, emite `BillingRecord` `annual_complement` por meses restantes incluyendo mes de activación, con descuento anual y IVA configurado; vínculo `source_record_id` al período/registro anual. No duplica mínimo.
- Bajas voluntarias: sin devolución automática solo si la regla jurídica está aprobada; hasta entonces no ejecutar devolución ni prometerla.

## Pagos, conciliación y ajustes

- `POST /admin/billing/{record}/payments`: registra pago manual con `idempotency_key`; rechaza referencia duplicada no reversada (`409`); no modifica el registro. Estados derivados: pendiente/parcial/pagado según suma no reversada.
- `POST /admin/billing/payments/{payment}/reconcile` y `POST /admin/billing/payments/{payment}/reverse`: concilian o revierten con auditoría, sin borrar historial (trigger bloquea DELETE).
- `POST /admin/billing/{record}/adjustments`: crea `BillingAdjustment` inmutable (`credit|debit|correction`) con neto/IVA/total y aprobación; nunca editar el registro cerrado.
- Reactivación tras pago: no duplica cargo de período ya pagado; registra evento de ciclo. Mora solo con reglas aprobadas (avisos/suspensión configurables).

## Exportación contable

- `POST /admin/billing/exports`: solo admin de plataforma; requiere `organization_id`; filtros opcionales (`from`, `to`, `record_kind`, `fiscal_document_status`); responde `201` con `id`, `sha256`, `row_count`, `download_token` (una vez), `expires_at`; audita `billing.export.created`.
- `GET /admin/billing/exports/{id}/download?token=...`: mismo administrador, token de un solo uso (hash en base), vigencia, checksum verificable; cada fila incluye `is_internal=true` y estado fiscal no fiscal mientras SIFEN esté pendiente.
- Aislamiento estricto por organización; intentos cruzados devuelven 403/404 y se auditan.

## Errores

- `403` sin rol/tenant o intento cruzado.
- `404` recurso de otro tenant/inexistente.
- `409` transición inválida, período cerrado o conflicto de idempotencia.
- `422` datos inválidos o regla pendiente que bloquea emisión definitiva (con detalle de regla).


## Cotización de ampliación

`POST /organization/subscription/capacity/quote` recibe `delta` y un motivo opcional.
Devuelve el resumen económico y un identificador opaco. La cotización vence a
los diez minutos y queda registrada con actor, organización, suscripción y
snapshot de condiciones en el historial comercial.

`POST /organization/subscription/capacity/expand` recibe solo `quote_id`.
Requiere administración de la organización y el permiso económico independiente
`billing_capacity`. Confirma contra el snapshot bajo bloqueo de la suscripción.
Un reintento con el mismo identificador conserva el resultado. Las cotizaciones
vencidas o con condiciones distintas deben solicitarse nuevamente.

La autorización económica permite ampliar plazas dentro del contrato vigente.
La contratación, renovación y cambios de condiciones contractuales requieren
una nueva manifestación del representante autorizado. Las operaciones comerciales
reales dependen de revisión jurídica y de una configuración fiscal aprobada.
