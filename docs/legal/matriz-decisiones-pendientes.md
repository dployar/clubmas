# Matriz de decisiones pendientes

**Fecha**: 2026-12-17 (actualizada 2026-12-27) · **Estado**: propuestas, no condiciones definitivas.
Seguimiento actualizado de las 18 decisiones y su estado de implementación: `docs/legal/matriz-final-decisiones-legales.md`. Las reglas de diseño técnico no constituyen aprobación jurídica ni fiscal.
Ninguna propuesta se incorpora como obligatoria sin aprobación del propietario y revisión jurídica.

> Detalle completo por decisión (documento afectado, opciones, impactos y
> responsable): `docs/commercial-launch/legal-decisions-18.md`.

| # | Decisión | Propuesta | Justificación | Impacto |
|---|---|---|---|---|
| 1 | Fecha de corte mensual | Primer día del mes calendario | Simple y predecible | Facturación |
| 2 | Altas, bajas y reactivaciones | Foto al corte: se factura el estado a esa fecha | Coherente con “colaborador habilitado” | Facturación |
| 3 | Ajustes en contratos anuales | Verificación al aniversario anual, ajuste en el siguiente período | Evita prorrateos complejos | Facturación |
| 4 | Medios y plazos de pago | Transferencia bancaria; 10 días desde la factura | Práctico para B2B | Cobro |
| 5 | Facturación y vencimientos | Factura mensual el día 1, vencimiento día 10 | Orden operativo | Cobro |
| 6 | Mora | Aviso a los 5 días; suspensión desde los 15 días | Gradual y razonable | Suspensión |
| 7 | Cancelación antes de renovación | Preaviso de 30 días | Estándar B2B | Renovación |
| 8 | Cambios de precio | Aviso de 60 días y respeto de los 12 meses | Transparencia | Contratos |
| 9 | Disponibilidad y soporte | Horario hábil de Asunción, canal de correo, mejor esfuerzo; SLA a definir | No prometer lo no implementado | Servicio |
| 10 | Exportación al terminar | A solicitud, por mecanismo seguro, en 30 días | Portabilidad | Datos |
| 11 | Conservación y eliminación | Ver NONIFY-LEG-009 | Privacidad | Datos |
| 12 | Puntos y cupones al finalizar | Cupones válidos hasta su vencimiento; puntos canjeables hasta el fin del período | Evita pérdida abrupta | Beneficios |
| 13 | Reclamos de comercios | Canal de correo; respuesta en 15 días; escalamiento a la empresa | Claridad | Consumidores |
| 14 | Responsabilidad contractual | Tope: importes pagados en los últimos 12 meses, salvo dolo o ley imperativa | Riesgo razonable | Contratos |
| 15 | Transferencias internacionales | Documentar mecanismo por proveedor; evaluar adecuación o garantías contractuales | Ley 7593 | Datos |
| 16 | Gestión de incidentes | Aviso a la empresa en 48 h; evaluación a autoridad según la ley | Seguridad | Datos |
| 17 | Aceptación de términos por versión | Implementar registro de aceptación con fecha y versión como feature independiente | Trazabilidad | Legal/técnico |
| 18 | DPO / oficial de protección | Evaluar si es exigible según la Ley 7593 | Cumplimiento | Legal |

## Reglas

- Las propuestas no son condiciones contratadas.
- Las que afecten consumidores deben respetar derechos irrenunciables.
- Las que afecten datos requieren revisión jurídica y técnica.
- Los plazos fiscales se confirman con asesoría tributaria.
