# Matriz final de decisiones legales y fiscales

**Fecha:** 2026-12-27 · **Estado:** documento de seguimiento; **no aprueba decisiones ni documentos legales**.
Ninguna decisión técnica se considera aprobación jurídica o fiscal. Los nueve documentos reales mantienen `approved=false`.

| # | Decisión | Regla comercial / diseño técnico | Estado | Aprobación del propietario | Documento afectado | Implementación relacionada | Responsable | Revisión jurídica | Revisión fiscal | Bloquea lanzamiento |
|---|---|---|---|---|---|---|---|---|---|---|
| D-01 | Fecha de corte mensual | Diseño implementado: aniversario de contratación; `day_1` conservado como alternativa configurable | Adoptado como diseño; pendiente aprobación contador | Diseño autorizado; aprobación final pendiente | NONIFY-LEG-004, LEG-002, FAQ | Feature 022 `billing_anchor`, calendario | Contador + propietario | Sí (reflejo contractual) | Sí | Sí |
| D-02 | Altas, bajas y reactivaciones | Capacidad contratada reutilizable; alta en período de activación sin prorrateo; reemplazo en plaza pagada sin cargo; bajas al período siguiente | Diseño adoptado; pendiente contador/abogado | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002 | Feature 022 `capacity_changes`, `billing_records` | Contador + propietario | Sí | Sí | Sí |
| D-03 | Ajustes en contratos anuales | Complementario por meses restantes incluyendo activación; sin renovación automática; sin devolución automática salvo obligación | Diseño implementado; devolución pendiente jurídico | Diseño autorizado; aprobación final pendiente | LEG-004 | Feature 022 complemento anual | Contador + abogado | Sí | Sí | Parcial |
| D-04 | Medios y plazos de pago | Transferencia bancaria, registro manual; vencimiento sujeto a definición | Propuesta; no fijado plazo | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002 | Registro de pagos feature 022 | Propietario + contador | Sí | Sí | Sí |
| D-05 | Facturación y vencimientos | Comprobante interno no fiscal; emisión y vencimiento configurables; SIFEN pendiente | Propuesta; bloqueado por contador | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002 | `billing_records`, exportación | Contador | Sí | Sí | Sí |
| D-06 | Mora | Aviso 10 días / suspensión 30 días como parámetros configurables `pending` | Pendiente abogado; no activado en producción real | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002 | Feature 022 `overdue_notice_days`, `overdue_suspend_days` | Abogado + propietario | Sí | No | Sí |
| D-07 | Cancelación antes de renovación | Solicitud en cualquier momento, efecto al fin del período, retiro posible, sin preaviso mínimo propuesto | Propuesta; pendiente abogado | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002 | Feature 022 `RequestCancellation`/`WithdrawCancellation` | Abogado + propietario | Sí | No | Sí |
| D-08 | Cambios de precio | Protección 12 meses; aviso y derecho a cancelar según aprobación | Protección aprobada; aviso pendiente | Diseño autorizado; aprobación final pendiente | LEG-004, LEG-002, `/precios` | Snapshot de tarifas | Abogado | Sí | No | Sí |
| D-09 | Disponibilidad y soporte | Mejor esfuerzo; SLA a definir; canal y horario pendientes | Pendiente propietario | Pendiente | LEG-002, LEG-004 | Sin cambio técnica | Propietario | Sí | No | Sí |
| D-10 | Exportación al terminar | Exportación manual asistida por operador como mínimo; automatización futura | Propuesta | Pendiente | LEG-001, LEG-006, LEG-009, LEG-002 | Exportación de miembros existente | Abogado + propietario | Sí | No | Sí para publicación |
| D-11 | Conservación y eliminación | Retención propuesta 30 diarios/12 semanales/12 mensuales **no activada**; anonimización legal 021 separada | Pendiente abogado/contador | Pendiente | LEG-009, LEG-001, LEG-006 | `retention.go` legal; backups sin borrado | Abogado + contador | Sí | Sí | Sí |
| D-12 | Puntos y cupones al finalizar | Cupones hasta vencimiento; puntos hasta fin de período | Propuesta | Pendiente | LEG-004, LEG-009, FAQ | Cupones existentes | Propietario | Sí | No | No inmediato |
| D-13 | Reclamos de comercios | Correo; respuesta 15 días; escalamiento | Propuesta | Pendiente | LEG-005, LEG-002 | Sin cambio técnica | Propietario | Sí | No | No |
| D-14 | Responsabilidad contractual | Tope 12 meses salvo dolo/ley imperativa | Propuesta | Pendiente | LEG-002, LEG-004 | Sin cambio técnica | Abogado | Sí | No | Sí |
| D-15 | Transferencias internacionales | Documentar mecanismo por proveedor; Cloudinary/EE.UU. pendiente | Pendiente abogado | Pendiente | LEG-001, LEG-006, LEG-008 | Sin cambio técnica | Abogado | Sí | No | Sí |
| D-16 | Incidentes de seguridad | Aviso 48/72 h y runbook; responsable pendiente | Propuesta | Pendiente | LEG-001, LEG-006, LEG-009 | Sin runbook formal aún | Abogado + propietario | Sí | No | Sí para DPA |
| D-17 | Aceptación por versión | Implementado registro de evidencia, idempotencia, exportación y retención (feature 021); representación explícita fusionada en PR #18 | Implementado; capacidad jurídica efectiva pendiente revisión | Integración técnica autorizada; validación jurídica pendiente | LEG-002, LEG-004, LEG-001 | Feature 021 + PR #18 | Propietario + abogado | Sí | No | Sí |
| D-18 | DPO / contacto privacidad | Contacto `hola@nonify.app`; evaluar DPO según reglamento | Propuesta | Pendiente | LEG-001, LEG-006 | Contacto público | Abogado | Sí | No | No con contacto |

## Reglas de uso

- Una casilla “Implementado” describe software y pruebas, no aprobación legal.
- Los textos de `resources/content/legal/` siguen en borrador (`approved=false`).
- Las reglas fiscales (IVA discriminado, RUC, timbrado, SIFEN, conservación) requieren
  validación del contador antes de emitir documentos reales.
- La política definitiva de cancelación, devoluciones y mora requiere revisión jurídica.

El PR #18 integra el control técnico. La aprobación del propietario y las revisiones profesional y fiscal pendientes se registran por decisión antes de habilitar contratación real.
