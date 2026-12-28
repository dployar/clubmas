# Research: Commercial Billing Lifecycle

Este documento evalúa el modelo solicitado y separa reglas aprobadas de propuestas pendientes. Ninguna propuesta se considera aprobada por aparecer aquí.

## Decisión 1 — Separación estricta entre reglas aprobadas y propuestas

- **Decisión**: modelar las reglas comerciales en una configuración versionada (`billing_rule_settings`) con estado `approved|pending`. Solo las reglas aprobadas pueden habilitar cobros o cálculos definitivos; una regla `pending` no tiene valor operativo y el cierre que dependa de ella queda en `pending_review`.
- **Rationale**: evita que una propuesta de diseño (aniversario, reemplazo sin cargo, cobro de altas) se convierta de hecho en política comercial y cumple la constitución sobre no cobrar sin aceptación.
- **Alternativas descartadas**: (a) hardcodear propuestas en el cálculo (riesgo de cobro no autorizado); (b) dejar la decisión solo en documentación sin control en base (deriva operativa).

## Decisión 2 — Modelo de plazas contratadas reutilizables (propuesta a evaluar)

- **Decisión propuesta**: separar **plaza contratada** (`ContractedSlot`) de **persona asignada** (`SlotAssignment`). Una plaza tiene identidad comercial estable, fecha de apertura/cierre y puede quedar libre u ocupada; una asignación vincula una plaza con una membresía activa durante un rango efectivo. Altas, bajas y reemplazos son eventos sobre asignaciones y plazas, no mutaciones del padrón histórico.
- **Evaluación**:
  - **Ventajas**: permite reemplazar a un colaborador sin crear una plaza nueva; deja trazable quién ocupó cada plaza y desde/hasta cuándo; separa la regla comercial "cuántas plazas se cobran" del dato operativo "qué personas usan el programa"; facilita auditoría y reconstrucción de períodos cerrados; evita reconstruir el pasado a partir de estados actuales de `organization_memberships`.
  - **Costos/riesgos**: requiere migrar el padrón actual a plazas iniciales, definir qué pasa con bajas definitivas (la plaza queda libre pero puede reutilizarse), y decidir si el mínimo de 15 incluidos se representa como 15 plazas incluidas o como capacidad incluida. Puede haber solapamientos si se asigna mal una plaza; requiere transacción y restricción de asignación activa única.
  - **Regla propuesta pendiente**: un reemplazo dentro del mismo período ocupa la misma plaza y no genera nuevo cargo; una baja sin reemplazo se refleja en el período siguiente. Ambas reglas requieren aprobación del propietario y del contador porque afectan ingresos.
- **Alternativas descartadas**: (a) seguir contando solo `organization_memberships.status = active` al corte (no distingue reemplazos ni reconstruye cambios posteriores al corte con precisión); (b) facturar por cada identidad histórica (duplicaría cargos en reemplazos).

## Decisión 3 — Ciclo por aniversario vs día 1 (propuesta a evaluar)

- **Decisión propuesta**: soportar ambos anclajes (`billing_anchor`: `day_1` | `anniversary`) en la lógica de calendario, con la regla activa controlada por configuración aprobada. El contrato anual siempre se ancla al inicio del contrato aceptado y cubre 12 meses completos.
- **Evaluación**:
  - **Día 1**: alineado con la implementación actual (`CutoffDay=1`); simple para administración; puede cobrar períodos parciales de uso cuando la contratación ocurre a mitad de mes si no se acota con la regla de primer período completo.
  - **Aniversario**: alinea cada período mensual con el día de contratación; facilita explicar "mes completo desde la contratación"; complica cortes de fin de mes (29/30/31) y reportes contables por mes calendario.
- **Regla propuesta pendiente**: elegir uno como comportamiento por defecto o por organización. Hasta aprobación, el sistema conserva día 1 y no migra contratos históricos.
- **Alternativas descartadas**: prorrateo diario (contradice la regla aprobada de sin prorrateo); corte móvil flotante sin fecha de contrato (genera períodos ambiguos).

## Decisión 4 — Altas, bajas y reactivaciones

- **Decisión propuesta**: registrar eventos de asignación con fecha efectiva y snapshot por período. Evaluar dos políticas de altas:
  - **Alternativa A (actual aproximada)**: un alta queda facturable en el período en que se activa; sin prorrateo, paga período completo.
  - **Alternativa B**: un alta queda facturable desde el siguiente corte.
- **Bajas y reemplazos**: baja programada libera la plaza; si se reasigna dentro del mismo período, evaluar sustitución sin cargo (propuesta). Reactivación dentro de un período ya pagado no vuelve a cobrar ese período; si se activa en un período abierto, requiere regla de alta.
- **Rationale**: el modelo actual cuenta membresías activas al corte, lo que mezcla altas/bajas dentro del período y no permite determinar con precisión reemplazos ni períodos ya pagados. El modelo de asignaciones efectivas hace verificable cada caso.
- **Pendiente**: A vs B, tratamiento de reemplazo, y si una baja definitiva libera la plaza para reutilizar sin reducir el mínimo contratado. Requiere aprobación del propietario/contador.

## Decisión 5 — Contratos anuales y complementario

- **Reglas aprobadas**: pago anticipado con 10% de descuento sobre mínimo y adicionales, protección de precio unitario 12 meses desde contratación. El descuento se aplica en aritmética entera PYG truncando hacia abajo.
- **Propuesta a evaluar**: factura complementaria por nuevas plazas durante los meses restantes, incluyendo el mes de activación, sin devolución automática por bajas voluntarias (sujeto a revisión jurídica). El ejemplo de 15 base + 5 altas en el mes 3 produce: `5 × Gs. 10.000 × 10 meses = Gs. 500.000`; descuento 10% = `Gs. 50.000`; neto `Gs. 450.000`; IVA ilustrativo 10% = `Gs. 45.000`; total `Gs. 495.000`.
- **Rationale**: documentar el cálculo verificable evita que el complementario se calcule como un segundo mínimo o con meses incorrectos. La alícuota de IVA no está aprobada; el 10% es solo ilustrativo y configurable.
- **Alternativas descartadas**: segunda factura con mínimo completo (duplicaría mínimo ya pagado); devolución automática proporcional (contradice la propuesta y requiere definición jurídica).

## Decisión 6 — Cancelación, mora y suspensión

- **Reglas aprobadas**: cancelación efectiva al finalizar el período contratado, sin renovación automática, acceso durante el período abonado salvo suspensión legítima, sin reembolsos automáticos salvo obligación legal/contractual. La matriz 2026-12-17 admite renovación solo si la empresa la aceptó expresamente: se interpreta como nueva aceptación expresa, no renovación automática silenciosa.
- **Propuesta a evaluar**: modelar estados como atributos/eventos (`cancellation_requested`, `scheduled_cancellation`, `overdue`, etc.) en lugar de una máquina de estados rígida; registrar una solicitud de cancelación no deshabilita acceso hasta la fecha efectiva.
- **Pendiente**: plazos de preaviso (D-07), aviso y suspensión por mora (D-06), y política de cupones ya emitidos (D-12). Se modelan como parámetros `pending` sin activar.
- **Rationale**: evita bloqueos prematuros y conserva trazabilidad de eventos; separar solicitud de efecto permite cancelar sin cortar acceso pagado.

## Decisión 7 — Facturación, IVA, comprobantes y conciliación

- **Aprobado como requisito técnico**: importes enteros PYG, separación neto/IVA/total, snapshot inmutable de precios/condiciones, comprobante interno marcado como no fiscal, historial y auditoría.
- **Propuesta de diseño**: ampliar `BillingRecord` con `net_amount`, `tax_amount`, `total_amount`, `currency` y `rule_snapshot`; usar `BillingRecord` de tipo complemento/ajuste con vínculo `source_record_id` y `BillingAdjustment` inmutable para diferencias; marcarlo `is_internal=true` y `fiscal_document_status='not_applicable_internal'` hasta habilitación SIFEN.
- **Conciliación**: los pagos son idempotentes por clave; la conciliación registra aplicación y diferencia, nunca modifica un registro cerrado. Si falta o sobra importe se crea un ajuste nuevo o se deja pendiente de revisión, coherente con la inmutabilidad de períodos cerrados de la constitución.
- **Pendiente**: alícuota de IVA, datos fiscales/SIFEN, plazos de pago (D-04), formato de exportación contable y política de redondeo (PYG entero sin decimales; descuento trunca hacia abajo como en cálculo actual).

## Decisión 8 — Idempotencia, concurrencia y auditoría

- **Decisión**: claves de idempotencia únicas en cierres, pagos, ajustes, eventos de ciclo y exportaciones; transacciones con bloqueo (`LockForUpdate`) por suscripción/período; restricciones únicas parciales en base para evitar doble cargo; auditoría con `tenancy.Write` sin datos personales innecesarios.
- **Rationale**: reenvíos de cierre o conciliación no duplican registros; la concurrencia de dos administradores se resuelve en base y no solo en UI.
- **Alternativas descartadas**: deduplicación en frontend o solo por consulta previa sin restricción única (carrera).

## Decisión 9 — Exportación contable

- **Decisión propuesta**: exportación bajo autorización administrativa, generación con POST auditada, descarga con token de un solo uso almacenado como hash, checksum SHA-256 verificable, filtros por rango/tenant, y columna/leyenda explícita de comprobante interno no fiscal. Reutilizar el patrón de exportación de feature 021 si se aprueba, sin mezclar evidencia legal con contable.
- **Rationale**: permite verificación y trazabilidad sin exponer tokens ni datos de otros tenants.
- **Pendiente**: formato definitivo (CSV/JSON) y requisitos del contador/SIFEN.

## Decisión 10 — Estrategia de pruebas

- **Decisión**: pruebas puras de cálculo y calendario (incluido ejemplo anual y bordes de fin de mes); pruebas de integración con PostgreSQL para concurrencia/idempotencia, snapshots inmutables, aislamiento por organización y exportación; pruebas feature de autorización y cancelación; E2E móvil/AA con datos ficticios. Todas las pruebas usan documentos/fechas/usuarios ficticios y no activan reglas pendientes.
- **Rationale**: la facturación es crítica; la constitución exige concurrencia, aislamiento y pruebas antes de integrar.
- **Alternativas descartadas**: solo pruebas unitarias (no detectan carreras ni fugas de tenant); pruebas contra producción (prohibido).
