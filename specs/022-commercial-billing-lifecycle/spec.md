# Feature Specification: Commercial Billing Lifecycle

**Feature Branch**: `022-commercial-billing-lifecycle`  
**Created**: 2026-12-25  
**Status**: Draft — solo especificación; reglas propuestas pendientes de aprobación del propietario, abogado y contador  
**Input**: Reglas comerciales establecidas y propuestas de ciclo de vida de suscripción/facturación para Nonify.

> Esta feature **no implementa** todavía el ciclo de facturación. Las reglas económicas actuales no se modifican sin aprobación expresa. No presenta comprobantes internos como facturas fiscales autorizadas; SIFEN y obligaciones tributarias quedan pendientes de validación del contador. `approved=false` en documentos legales se conserva.

## Clarifications

### Session 2026-12-27 — decision design adopted for implementation

- Q: ¿Cómo se representa la capacidad incluida de 15 colaboradores? → A: como capacidad incluida del plan, no como 15 registros individuales de plaza; la capacidad adicional contratada se modela aparte y es reutilizable.
- Q: ¿Qué modos de cobro se adoptan como diseño de implementación? → A: altas en período de activación sin prorrateo (`activation_period`), reemplazo sin cargo reutilizando capacidad (`reuse_paid_capacity`), ciclo por aniversario de contratación (`contract_anniversary`) y complementario anual por meses restantes incluyendo el de activación (`remaining_months_including_activation`). Las reglas que requieran aprobación jurídica o fiscal permanecen `pending` para uso real.
- Q: ¿Cómo se valida `BillingRuleSetting`? → A: con columnas tipadas por regla (`integer_value`, `text_value`, `boolean_value`) y validación por `rule_key`; se elimina el JSONB arbitrario.
- Q: ¿Cómo se evitan solapamientos y sobreasignación? → A: unicidad/índices en base, trigger de no solapamiento de períodos, bloqueo transaccional de la suscripción para ampliaciones y asignaciones, e idempotencia única.
- Q: ¿La renovación puede ser automática? → A: no existe renovación automática silenciosa; toda renovación exige nueva manifestación expresa de voluntad.

### Session 2026-12-27 — planificación inicial

- Q: ¿Las reglas propuestas de inicio de ciclo (día 1 vs aniversario), cobro de altas (alternativa A vs B), reemplazo sin cargo, devolución anual y preaviso de cancelación quedan aprobadas con esta especificación? → A: No; siguen pendientes de aprobación expresa del propietario, abogado y contador y se modelan como parámetros configurables bloqueados hasta esa decisión.
- Q: ¿El modelo de plazas contratadas reutilizables reemplaza el padrón de colaboradores activos como base de facturación? → A: Se evalúa como propuesta de diseño separando plaza contratada de persona asignada; la regla de facturación por plaza o por colaborador activo no se fija hasta aprobación y debe quedar parametrizada.
- Q: ¿La conciliación de pagos puede modificar el importe de un período o comprobante ya cerrado? → A: No; los registros cerrados son inmutables. La conciliación registra pagos, diferencias y, si corresponde, un registro de ajuste nuevo y trazable; nunca reescribe el emitido.
- Q: ¿Los comprobantes internos pueden presentarse como factura fiscal? → A: No; todo comprobante interno queda marcado `is_internal=true` y como no fiscal hasta validación de SIFEN por el contador.
- Q: ¿Los plazos de mora, preaviso de cancelación y alícuota de IVA quedan fijados en esta feature? → A: No; dependen de D-04, D-06, D-07 y de la validación del contador. El IVA del ejemplo se conserva como ilustrativo y configurable.

## Alcance y reglas establecidas

### Matriz de estado de reglas

| Regla | Estado | Fuente |
|---|---|---|
| Gs. 150.000 + IVA mínimo mensual, hasta 15 colaboradores; Gs. 10.000 + IVA adicional | Aprobada | Matriz de condiciones comerciales 2026-12-17 |
| Prueba gratuita de exactamente 30 días, sin conversión automática | Aprobada | Matriz 2026-12-17 y spec |
| Altas sin prorrateo (mes completo) y protección de precio 12 meses | Aprobada | Matriz 2026-12-17 y constitución |
| Descuento anual 10% por pago anticipado | Aprobada | Matriz 2026-12-17 y constitución |
| Cancelación efectiva al finalizar el período contratado; sin renovación automática | Aprobada | Matriz 2026-12-17 y spec |
| Sin devolución automática por baja voluntaria | Adoptada como diseño; sujeta a revisión jurídica para activación real | Spec §Reglas propuestas 3 |
| Separación neto/IVA/total en PYG y snapshot de condiciones | Aprobada como requisito técnico; alícuota pendiente del contador | Spec y constitución |
| Comprobante interno diferenciado de factura fiscal (SIFEN) | Aprobada como restricción técnica; validación fiscal pendiente | Spec y D-04/D-11 |
| Inicio de período por aniversario de contratación (con `day_1` configurable) | Adoptada como diseño de implementación | Decisiones 2026-12-27 |
| Altas: cobro en período de activación sin prorrateo (alternativa A) | Adoptada como diseño de implementación | Decisiones 2026-12-27 |
| Reemplazo dentro del mismo período reutilizando capacidad pagada sin nuevo cargo | Adoptada como diseño de implementación | Decisiones 2026-12-27 |
| Contrato anual con complementario por altas y mes de activación incluido | Adoptada como diseño; ejemplo verificado; devolución pendiente jurídica | Decisiones 2026-12-27 |
| Estado contractual, financiero y de acceso separados, con eventos/atributos | Adoptada como diseño de implementación | Decisiones 2026-12-27 |
| Mora (10/30 días) y preaviso de cancelación | Parámetros configurables; pendientes de abogado (D-06/D-07), no activados como cláusula definitiva | D-06, D-07 |
| Conciliación de pagos y ajustes inmutables | Adoptada como diseño de implementación | Decisiones 2026-12-27 |



- Gs. 150.000 + IVA por mes por hasta 15 colaboradores.
- Gs. 10.000 + IVA por colaborador adicional.
- Prueba gratuita de exactamente 30 días.
- Descuento anual del 10%.
- Sin renovación automática.
- Sin prorrateo.
- Protección del precio durante 12 meses.
- Cancelación voluntaria efectiva al finalizar el período contratado.
- Separación de importe neto, IVA y total en PYG; snapshot de precios y condiciones.
- Comprobantes internos diferenciados de facturas fiscales (SIFEN pendiente).

## Reglas propuestas para aprobación (no fijadas)

1. **Inicio de suscripción**: iniciar un período mensual completo desde la contratación efectiva, con opción a evaluar contra corte por aniversario de contratación. La prueba gratuita no se extiende automáticamente; al vencer, si no hay contratación expresa, suspender acceso. No cobrar sin contratación expresa.
2. **Altas y bajas**: adicionales facturados por período completo desde la activación. Bajas reflejadas en el siguiente período. Reactivaciones sin doble cobro. Registro verificable de colaboradores facturables. Definir si un colaborador dado de baja y reemplazado por otro dentro del mismo período genera cobro del reemplazo o se considera sustitución sin cargo.
3. **Contratos anuales**: pago anticipado de 12 meses; descuento del 10% sobre mínimo y adicionales; precio unitario protegido; factura complementaria por nuevos colaboradores durante los meses restantes, incluyendo el mes de activación; sin devolución automática por bajas voluntarias (sujeto a revisión jurídica).
4. **Ejemplo anual corregido y verificado**: contrato anual de 15 colaboradores. Cinco colaboradores adicionales ingresan en el tercer mes → meses restantes: 10 → 5 × Gs. 10.000 × 10 = Gs. 500.000 netos → descuento del 10% = Gs. 50.000 → total neto complementario = Gs. 450.000 → IVA ilustrativo 10% = Gs. 45.000 → total complementario = Gs. 495.000.
5. **Ciclo de suscripción**: diferenciar `trial`, `trial_expired`, `pending_payment`, `active`, `cancellation_requested`, `scheduled_cancellation`, `cancelled`, `overdue`, `suspended`, `expired`. Evaluar modelar conceptos como eventos/atributos en lugar de estados mutuamente excluyentes, evitando complejidad innecesaria. Una solicitud de cancelación no deshabilita una suscripción pagada hasta el fin del período.
6. **Facturación**: contemplar importe neto, IVA, total, moneda PYG, snapshot de precios, descuentos, ajustes, conciliación de pagos, idempotencia, historial y exportación contable.

## Actores

- Propietario de Nonify (aprueba reglas económicas y excepciones).
- Contador (valida SIFEN/IVA y conservación fiscal).
- Abogado (revisa cláusulas de mora, cancelación y responsabilidad).
- Administrador de plataforma (cierra períodos, concilia pagos, emite ajustes).
- Administrador empresarial (contrata, da de alta/baja colaboradores, cancela).
- Colaborador (impactado por altas/bajas; no contrata).

## User Scenarios & Testing

### US1 — Prueba gratuita y primer período pago (P1)

**Independent Test**: iniciar prueba de 30 días, vencer a mitad de mes sin contratación → acceso suspendido sin período pago; con contratación expresa → se crea primer período completo.

**Acceptance Scenarios**:

1. **Given** una empresa inicia prueba el 15/02, **When** pasan 30 días (17/03), **Then** la prueba vence exactamente y no se cobra ni se extiende hasta el siguiente corte.
2. **Given** la prueba venció sin aceptación, **When** el 18/03 intenta contratar, **Then** se requiere contratación expresa y el nuevo período inicia en el corte definido (01/04 o aniversario aprobado).
3. **Given** contratación expresa antes del vencimiento, **When** se registra aceptación, **Then** el primer período pago inicia el primer corte o día 1 del mes siguiente según la regla aprobada, sin cobro retroactivo.

### US2 — Altas, bajas y reactivaciones sin doble cobro (P1)

**Independent Test**: facturar con 15 colaboradores, alta del 16º a mitad de período, baja posterior, reactivación; verificar importes y ausencia de doble cobro.

**Acceptance Scenarios**:

1. **Given** 15 colaboradores, **When** ingresa el 16º el día 20, **Then** según la alternativa aprobada (A: cobro en el período de activación sin prorrateo; B: desde el siguiente corte) el registro facturable queda verificable.
2. **Given** una baja el día 10, **When** se cierra el período, **Then** la baja se refleja en el período siguiente sin error de reconstrucción.
3. **Given** un colaborador dado de baja y otro que ingresa en el mismo período, **When** se evalúa la substitución, **Then** la regla aprobada define si hay cobro y no se duplica.

### US3 — Contratos anuales y complementario (P2)

**Independent Test**: contrato anual de 15, cinco altas en el mes 3; calcular complemento 450.000 netos + IVA 45.000 = 495.000 y mantener precio protegido 12 meses.

**Acceptance Scenarios**:

1. **Given** contrato anual pagado, **When** ingresan 5 colaboradores en el mes 3, **Then** se emite complemento por 10 meses restantes con descuento del 10%: 450.000 netos, 45.000 IVA ilustrativo, 495.000 total.
2. **Given** baja voluntaria en contrato anual, **When** se consulta devolución, **Then** no hay devolución automática (sujeto a revisión jurídica).
3. **Given** un cambio de tarifa, **When** el contrato está dentro de los 12 meses de protección, **Then** conserva el precio unitario pactado.

### US4 — Ciclo de cancelación, mora y suspensión (P2)

**Independent Test**: solicitar cancelación en período pagado; mantener acceso hasta el fin; mora con aviso y suspensión posterior; reactivación por pago sin doble cobro.

**Acceptance Scenarios**:

1. **Given** suscripción activa con período pagado hasta 30/04, **When** solicita cancelación el 20/04, **Then** acceso y período continúan hasta 30/04 y no se cobra 01/05.
2. **Given** factura vencida, **When** se aplica la regla aprobada de mora (aviso y suspensión), **Then** se registran eventos y no se borra historial.
3. **Given** pago conciliado, **When** se reactiva, **Then** no se duplica el cobro del período ya pagado.

### US5 — Facturación con neto, IVA y total (P2)

**Independent Test**: cerrar período con 20 colaboradores: mostrar 200.000 neto (150.000 mínimo + 5×10.000), IVA ilustrativo 20.000, total 220.000; con descuento anual del 10% y snapshot inmutable.

**Acceptance Scenarios**:

1. **Given** un cierre de período, **When** se persiste el registro, **Then** incluye importe neto, IVA, total, moneda PYG, snapshot de precios y descuentos.
2. **Given** un reenvío del cierre, **When** se repite la solicitud, **Then** es idempotente y no duplica cargos.
3. **Given** exportación contable, **When** se solicita, **Then** solo contiene comprobantes internos identificados como no fiscales.

## Requirements

- **FR-001**: La prueba gratuita MUST durar exactamente 30 días y no extenderse automáticamente hasta el siguiente corte.
- **FR-002**: Al vencer la prueba sin contratación expresa, el sistema MUST suspender el acceso; no cobrar sin contratación expresa.
- **FR-003**: El primer período pago MUST iniciar en un período mensual completo por aniversario de contratación para contratos nuevos, sin cobro retroactivo.
- **FR-004**: Las altas MUST reutilizar capacidad disponible. Una ampliación requiere cotización del servidor y confirmación explícita por un actor con autorización económica. Se cobra el período de activación sin prorrateo.
- **FR-005**: Las reducciones de capacidad solicitadas MUST reflejarse en el siguiente período aplicable. Una baja libera la plaza para reemplazo sin cargo y no reduce la capacidad contratada.
- **FR-006**: Reactivaciones MUST no generar doble cobro del mismo período.
- **FR-007**: Contratos anuales MUST pagarse anticipadamente por 12 meses, con descuento del 10% sobre mínimo y adicionales, precio unitario protegido 12 meses y factura complementaria por nuevos colaboradores durante los meses restantes incluyendo el mes de activación.
- **FR-008**: El complemento anual MUST calcularse como en el ejemplo corregido (15 base + 5 altas en mes 3 → 5 × 10.000 × 10 = 500.000; descuento 10% = 50.000; neto 450.000; IVA ilustrativo 45.000; total 495.000).
- **FR-009**: Sin devolución automática por bajas voluntarias en contratos anuales, sujeto a revisión jurídica.
- **FR-010**: Una solicitud de cancelación de suscripción pagada MUST NOT deshabilitar el acceso antes de finalizar el período contratado.
- **FR-011**: El ciclo de suscripción MUST diferenciar trial, trial_expired, pending_payment, active, cancellation_requested, scheduled_cancellation, cancelled, overdue, suspended y expired, evaluando eventos/atributos en lugar de estados excluyentes.
- **FR-012**: La facturación MUST separar importe neto, IVA, importe total, moneda PYG, snapshot de precios, descuentos y ajustes.
- **FR-013**: Los cierres y registros MUST ser idempotentes y auditables; la conciliación de pagos y la exportación contable MUST conservar historial.
- **FR-014**: Los comprobantes internos MUST identificarse como no fiscales hasta validación de SIFEN por el contador.
- **FR-015**: La mora y suspensión MUST seguir la regla aprobada y registrar eventos sin borrar historial.
- **FR-016**: No renovación automática; al finalizar un período vencido sin nueva contratación expresa, no generar cargos futuros.

## Success Criteria

- **SC-001**: 100% de pruebas de prueba gratuita de 30 días sin extensión automática.
- **SC-002**: 0 casos de doble cobro por reactivación o reenvío idempotente.
- **SC-003**: Cálculo anual con el ejemplo de 5 altas en mes 3 produce exactamente 450.000 netos, 45.000 IVA ilustrativo y 495.000 total.
- **SC-004**: 0 deshabilitaciones anticipadas por solicitud de cancelación en período pagado.
- **SC-005**: Todo registro facturable incluye neto, IVA y total en PYG con snapshot de precios.
- **SC-006**: 100% de altas/bajas/reemplazos tienen registro verificable con efecto conforme a la regla aprobada.
- **SC-007**: Exportación contable diferencia comprobante interno de factura fiscal y mantiene historial verificable.

## Assumptions

- Las reglas propuestas requieren aprobación explícita del propietario, contador y abogado antes de implementarse.
- IVA ilustrativo será confirmado por el contador; SIFEN/RUC pendientes.
- No se modifica la implementación de facturación actual en esta feature especificada.
- La base de datos será PostgreSQL 18; sin dependencia de MCP nativo.
