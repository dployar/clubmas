# Paquete legal consolidado — 18 decisiones

**Fecha:** 2026-12-21 · **Base:** `docs/legal/matriz-decisiones-pendientes.md` (2026-12-17)
**Estado:** propuestas para revisión profesional. Ninguna decisión está aprobada.
`approved=false` en los nueve documentos de `resources/content/legal/`.

> Este documento no es asesoramiento jurídico. Cada decisión debe ser aprobada por
> el propietario y, cuando corresponda, por un abogado habilitado en Paraguay o un
> contador público. La Ley 7593/2025 entra en vigor el 2027-11-27; la Ley 4868/2013
> y la Ley 1334/1998 están vigentes.

## Cómo leer la matriz

- **Responsable de aprobación** es el aprobador principal; el propietario siempre
  conserva la decisión final.
- **Bloquea lanzamiento**: `Sí` significa que no debe publicarse el documento o
  habilitarse la captación sin resolverlo; `No` significa que puede lanzarse con la
  propuesta documentada y revisarse después.
- Las referencias `NONIFY-LEG-00x` corresponden a `docs/legal/README.md`.
- Las condiciones comerciales ya aprobadas el 2026-12-17 están en
  `docs/legal/matriz-condiciones-comerciales.md`; aprobarlas no aprueba los
  documentos que las incorporan.

---

## A. Decisiones del propietario

### A1. Medios y plazos de pago (matriz #4)

| Campo | Detalle |
|---|---|
| Identificador | D-04 |
| Tema | Medios y plazos de pago |
| Documento afectado | NONIFY-LEG-002 (términos), NONIFY-LEG-004 (contrato de suscripción) |
| Situación actual | Propuesta: transferencia bancaria, 10 días desde la factura. No hay débito automático implementado. |
| Opciones disponibles | (a) Solo transferencia, 10 días; (b) transferencia, 15 días; (c) agregar pasarela de cobro cuando exista; (d) débito automático (no implementado). |
| Recomendación | (a) con previsión contractual de sumar otros medios con aviso. |
| Impacto comercial | Plazo más largo mejora la conversión B2B; más corto mejora el flujo de caja. |
| Impacto técnico | Ninguno para (a)/(b): la facturación se registra manualmente. (c)/(d) requieren integración de pagos. |
| Impacto jurídico | Debe estar claro cuándo se considera pagada la factura y qué ocurre con la mora. |
| Responsable de aprobación | Propietario (con visto bueno del contador) |
| ¿Bloquea el lanzamiento? | Sí — el contrato no debe firmarse sin medios y plazo de pago. |

### A2. Disponibilidad y soporte (matriz #9)

| Campo | Detalle |
|---|---|
| Identificador | D-09 |
| Tema | Disponibilidad, horario y soporte |
| Documento afectado | NONIFY-LEG-002, NONIFY-LEG-004, FAQ pública |
| Situación actual | Propuesta: horario hábil de Asunción, canal de correo, mejor esfuerzo; SLA por definir. La infraestructura es un solo Droplet. |
| Opciones disponibles | (a) Mejor esfuerzo sin SLA; (b) SLA 99,5% con crédito; (c) SLA 99,9%; (d) soporte extendido con costo. |
| Recomendación | (a) al lanzar, con SLA explícitamente “a definir” y sin prometer disponibilidad no medida; revisar a los 3 meses. |
| Impacto comercial | Un SLA fuerte ayuda a vender a empresas; uno incumplible genera penalidades. |
| Impacto técnico | SLA formal exige monitoreo externo, guardias y redundancia hoy inexistentes. |
| Impacto jurídico | Evitar promesas de disponibilidad que no puedan probarse; el consumidor tiene derechos irrenunciables. |
| Responsable de aprobación | Propietario |
| ¿Bloquea el lanzamiento? | Sí — debe quedar escrito qué soporte se ofrece. |

### A3. Puntos y cupones al finalizar (matriz #12)

| Campo | Detalle |
|---|---|
| Identificador | D-12 |
| Tema | Vigencia de puntos y cupones al terminar el contrato |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-009, FAQ de colaboradores |
| Situación actual | Propuesta: cupones válidos hasta su vencimiento; puntos canjeables hasta el fin del período. No hay programa de puntos implementado como módulo separado. |
| Opciones disponibles | (a) Propuesta actual; (b) cortar todo al terminar; (c) extender 30 días; (d) canjear cupones solo mientras el programa esté habilitado. |
| Recomendación | (a), con aviso previo a la organización y a los colaboradores. |
| Impacto comercial | (b) perjudica la percepción de los colaboradores; (a) es más justo y predecible. |
| Impacto técnico | Requiere verificar que el canje siga funcionando tras la suspensión de la organización. |
| Impacto jurídico | Evitar enriquecimiento injusto y reclamos de consumidores; documentar el aviso. |
| Responsable de aprobación | Propietario |
| ¿Bloquea el lanzamiento? | No — puede lanzarse con la propuesta actual documentada. |

### A4. Reclamos de comercios (matriz #13)

| Campo | Detalle |
|---|---|
| Identificador | D-13 |
| Tema | Canal y plazos de reclamos de comercios |
| Documento afectado | NONIFY-LEG-005 (acuerdo de comercios), NONIFY-LEG-002 |
| Situación actual | Propuesta: canal de correo, respuesta en 15 días, escalamiento a la empresa. |
| Opciones disponibles | (a) 15 días; (b) 10 días; (c) 30 días; (d) formulario estructurado en la plataforma (no implementado). |
| Recomendación | (a) por correo al iniciar; (d) como mejora futura. |
| Impacto comercial | Un plazo corto es un argumento de confianza para comercios. |
| Impacto técnico | (a) no requiere código; (d) sí. |
| Impacto jurídico | Debe distinguirse reclamo del comercio de reclamo del consumidor (Ley 1334/1998). |
| Responsable de aprobación | Propietario (con revisión del abogado) |
| ¿Bloquea el lanzamiento? | No — el canal de correo puede operar desde el primer día. |

### A5. Aceptación de términos por versión (matriz #17)

| Campo | Detalle |
|---|---|
| Identificador | D-17 |
| Tema | Registro probatorio de aceptación por versión |
| Documento afectado | NONIFY-LEG-002, NONIFY-LEG-004, NONIFY-LEG-001; feature técnica independiente |
| Situación actual | No implementado. `docs/legal/REVISION-CONSISTENCIA.md` lo registra como brecha. |
| Opciones disponibles | (a) Implementar registro con fecha, versión, usuario e IP mínima; (b) aceptación por correo electrónico documentada manualmente; (c) no registrar. |
| Recomendación | (a) antes de contratar la primera empresa paga; (b) como solución temporal para el piloto. |
| Impacto comercial | Permite probar qué versión aceptó cada cliente; evita disputas. |
| Impacto técnico | Nueva migración, modelo, pantalla y aviso de cambios; debe pasar por su propia especificación. |
| Impacto jurídico | Alto: sin prueba de aceptación es difícil oponer los términos al cliente. |
| Responsable de aprobación | Propietario (producto) + abogado |
| ¿Bloquea el lanzamiento? | Sí para contratos pagos; No para el piloto con carta de aceptación firmada. |

---

## B. Decisiones del abogado

### B1. Mora (matriz #6)

| Campo | Detalle |
|---|---|
| Identificador | D-06 |
| Tema | Aviso de mora y suspensión |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002 |
| Situación actual | Propuesta: aviso a los 5 días; suspensión desde los 15 días. No implementado automáticamente. |
| Opciones disponibles | (a) Propuesta; (b) 10/30 días; (c) suspensión inmediata al vencer; (d) suspensión gradual con reactivación. |
| Recomendación | (b) 10/30 días: más proporcional y compatible con el preaviso de cancelación de 30 días. |
| Impacto comercial | Suspender demasiado pronto aumenta la baja; demasiado tarde aumenta la mora. |
| Impacto técnico | Requiere estados de suscripción claros y registro de avisos; el flujo existe parcialmente. |
| Impacto jurídico | Debe respetar el debido proceso contractual y no impedir el canje de cupones ya emitidos sin regla expresa. |
| Responsable de aprobación | Abogado (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí — es una cláusula central del contrato. |

### B2. Cancelación antes de renovación (matriz #7)

| Campo | Detalle |
|---|---|
| Identificador | D-07 |
| Tema | Preaviso de cancelación |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002 |
| Situación actual | Propuesta: 30 días. |
| Opciones disponibles | (a) 30 días; (b) 15 días; (c) sin preaviso, efecto al fin del período; (d) 60 días. |
| Recomendación | (a), con recordatorio automático 45 días antes del fin del período (a implementar). |
| Impacto comercial | Un preaviso largo puede frustrar clientes; uno corto complica la planificación. |
| Impacto técnico | Falta el recordatorio automático; el estado de cancelación existe. |
| Impacto jurídico | Compatible con renovación solo expresa; el consumidor conserva derechos imperativos. |
| Responsable de aprobación | Abogado (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí. |

### B3. Cambios de precio (matriz #8)

| Campo | Detalle |
|---|---|
| Identificador | D-08 |
| Tema | Aviso y protección ante cambios de precio |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002, página `/precios` |
| Situación actual | Propuesta: aviso de 60 días y respeto de los 12 meses de protección. |
| Opciones disponibles | (a) Propuesta; (b) aviso de 30 días; (c) sin cambios durante el primer año; (d) indexación por inflación. |
| Recomendación | (a) + derecho a cancelar sin penalidad si no se acepta el cambio. |
| Impacto comercial | La protección de 12 meses es un argumento de venta. |
| Impacto técnico | El precio está configurado en base de datos; no hay notificación automática. |
| Impacto jurídico | La modificación unilateral puede ser abusiva; debe prever aceptación o cancelación. |
| Responsable de aprobación | Abogado (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí. |

### B4. Exportación al terminar (matriz #10)

| Campo | Detalle |
|---|---|
| Identificador | D-10 |
| Tema | Exportación de datos al terminar el contrato |
| Documento afectado | NONIFY-LEG-001, NONIFY-LEG-006, NONIFY-LEG-009, NONIFY-LEG-002 |
| Situación actual | Propuesta: a solicitud, por mecanismo seguro, en 30 días. Solo existe exportación de miembros en Excel. |
| Opciones disponibles | (a) Exportación manual asistida por el operador; (b) automatizada desde el panel; (c) solo a solicitud; (d) sin exportación. |
| Recomendación | (a) al lanzar, con (b) como feature; documentar formato, canal seguro y plazo. |
| Impacto comercial | Es requisito de portabilidad que las empresas van a preguntar. |
| Impacto técnico | Falta una exportación completa y segura; el proceso manual debe tener runbook y registro. |
| Impacto jurídico | Alto: la Ley 7593/2025 reconoce portabilidad; no prometer lo que no existe. |
| Responsable de aprobación | Abogado (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí para publicar las cláusulas actuales; puede lanzarse con procedimiento manual documentado. |

### B5. Conservación y eliminación (matriz #11)

| Campo | Detalle |
|---|---|
| Identificador | D-11 |
| Tema | Plazos y mecanismo de conservación/eliminación |
| Documento afectado | NONIFY-LEG-009, NONIFY-LEG-001, NONIFY-LEG-006 |
| Situación actual | Plazos propuestos en borrador; no hay job automático de eliminación ni anonimización. |
| Opciones disponibles | (a) Aprobar plazos y ejecutar eliminación manual trimestral; (b) implementar job automático; (c) conservar indefinidamente (no recomendado). |
| Recomendación | Aprobar plazos con el abogado y el contador; implementar (b) antes de escalar; (a) mientras tanto. |
| Impacto comercial | La retención indefinida es un riesgo en licitaciones y en confianza. |
| Impacto técnico | Falta el job; hay tablas de auditoría y backups que deben coordinarse. |
| Impacto jurídico | Alto: principio de finalidad y limitación temporal de la Ley 7593/2025. |
| Responsable de aprobación | Abogado (con el contador por plazos fiscales) |
| ¿Bloquea el lanzamiento? | Sí para publicar las políticas; el lanzamiento puede hacerse con proceso manual aprobado. |

### B6. Responsabilidad contractual (matriz #14)

| Campo | Detalle |
|---|---|
| Identificador | D-14 |
| Tema | Tope de responsabilidad |
| Documento afectado | NONIFY-LEG-002, NONIFY-LEG-004 |
| Situación actual | Propuesta: tope de importes pagados en 12 meses, salvo dolo o ley imperativa. |
| Opciones disponibles | (a) Propuesta; (b) tope menor (6 meses); (c) sin tope; (d) tope diferenciado consumidor/B2B. |
| Recomendación | (d): tope B2B razonable y régimen pleno frente a consumidores. |
| Impacto comercial | Un tope muy bajo puede ser rechazado por empresas grandes. |
| Impacto técnico | Ninguno. |
| Impacto jurídico | Alto: la Ley 1334/1998 (art. 28) sanciona cláusulas abusivas. |
| Responsable de aprobación | Abogado |
| ¿Bloquea el lanzamiento? | Sí. |

### B7. Transferencias internacionales (matriz #15)

| Campo | Detalle |
|---|---|
| Identificador | D-15 |
| Tema | Transferencias internacionales de datos |
| Documento afectado | NONIFY-LEG-001, NONIFY-LEG-006, NONIFY-LEG-008 |
| Situación actual | Proveedores verificados: DigitalOcean (EE. UU., NYC1), Cloudinary (EE. UU. por defecto), Resend, Cloudflare, Neon, GitHub. Mecanismos: SCC de la UE y DPF de EE. UU. donde aplican; no evaluados por proveedor. |
| Opciones disponibles | (a) Evaluar y documentar mecanismo por proveedor; (b) restringir procesamiento al país; (c) cambiar proveedores; (d) solo avalar con garantías contractuales. |
| Recomendación | (a) con dictamen del abogado sobre Ley 7593/2025 art. 19; para Cloudinary, ver `cloudinary-transfer-decision.md`. |
| Impacto comercial | Necesario para vender a empresas con áreas legales. |
| Impacto técnico | Restringir regiones puede impactar latencia y costo. |
| Impacto jurídico | Alto: es una de las brechas ALTA de la revisión de consistencia (L6). |
| Responsable de aprobación | Abogado |
| ¿Bloquea el lanzamiento? | Sí. |

### B8. Gestión de incidentes (matriz #16)

| Campo | Detalle |
|---|---|
| Identificador | D-16 |
| Tema | Notificación de incidentes de seguridad |
| Documento afectado | NONIFY-LEG-001, NONIFY-LEG-006, NONIFY-LEG-009 |
| Situación actual | Propuesta: aviso a la empresa en 48 h; evaluación a autoridad según la ley. No hay runbook formal ni responsable designado. |
| Opciones disponibles | (a) Runbook mínimo + 48 h; (b) 72 h (alineado a Ley 7593 art. 17); (c) sin compromiso hasta implementar. |
| Recomendación | (b) 72 h con evaluación previa; redactar el runbook y designar responsable antes de publicar el DPA. |
| Impacto comercial | Un DPA creíble es requisito de empresas. |
| Impacto técnico | Requiere registro de accesos, alertas y plantilla de notificación. |
| Impacto jurídico | Alto: obligación de notificación de brechas. |
| Responsable de aprobación | Abogado (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí para publicar el DPA con la cláusula actual. |

### B9. Oficial de protección de datos / DPO (matriz #18)

| Campo | Detalle |
|---|---|
| Identificador | D-18 |
| Tema | Necesidad de DPO u oficial de protección |
| Documento afectado | NONIFY-LEG-001, NONIFY-LEG-006 |
| Situación actual | No designado; la Ley 7593/2025 remite parte del requisito a la reglamentación (art. 18). |
| Opciones disponibles | (a) Designar interno; (b) servicio externo; (c) no designar hasta el reglamento; (d) designar un contacto de privacidad aunque no sea DPO formal. |
| Recomendación | (d) ahora: `hola@nonify.app` como contacto de privacidad documentado; reevaluar (a)/(b) con el abogado cuando salga el reglamento. |
| Impacto comercial | Un contacto claro de privacidad es esperable por empresas. |
| Impacto técnico | Ninguno. |
| Impacto jurídico | Medio: evita incumplir cuando la reglamentación lo exija. |
| Responsable de aprobación | Abogado |
| ¿Bloquea el lanzamiento? | No, con contacto de privacidad publicado y evaluación documentada. |

---

## C. Decisiones del contador

### C1. Fecha de corte mensual (matriz #1)

| Campo | Detalle |
|---|---|
| Identificador | D-01 |
| Tema | Fecha de corte de facturación |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002, FAQ de precios |
| Situación actual | Propuesta: primer día del mes calendario. |
| Opciones disponibles | (a) Mes calendario; (b) aniversario de contratación; (c) corte quincenal. |
| Recomendación | (a) por simplicidad operativa y fiscal. |
| Impacto comercial | El cliente entiende mejor “se factura el día 1”. |
| Impacto técnico | La facturación ya usa períodos; confirmar que coincide con el día 1. |
| Impacto jurídico | Debe reflejarse en el contrato y en los comprobantes. |
| Responsable de aprobación | Contador (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí — define cómo se emite la primera factura. |

### C2. Altas, bajas y reactivaciones (matriz #2)

| Campo | Detalle |
|---|---|
| Identificador | D-02 |
| Tema | Cómo se factura un colaborador habilitado que entra o sale |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002 |
| Situación actual | Propuesta: foto al corte; se factura el estado a esa fecha. Altas del período se facturan mes completo. |
| Opciones disponibles | (a) Foto al corte; (b) prorrateo diario; (c) alta el mes siguiente. |
| Recomendación | (a) con regla expresa para bajas del mismo período. |
| Impacto comercial | El prorrateo diario es más “justo” pero difícil de explicar y auditar. |
| Impacto técnico | Requiere prueba de facturación con alta, baja y reactivación antes de cobrar. |
| Impacto jurídico | La regla debe ser transparente y no contrariar derechos del consumidor. |
| Responsable de aprobación | Contador (con el propietario) |
| ¿Bloquea el lanzamiento? | Sí. |

### C3. Ajustes en contratos anuales (matriz #3)

| Campo | Detalle |
|---|---|
| Identificador | D-03 |
| Tema | Ajuste de precio en contratos anuales |
| Documento afectado | NONIFY-LEG-004 |
| Situación actual | Propuesta: verificación al aniversario anual, ajuste en el siguiente período. |
| Opciones disponibles | (a) Aniversario; (b) ajuste inmediato con prorrateo; (c) sin ajuste hasta renovar. |
| Recomendación | (a). |
| Impacto comercial | Evita reclamos por cambios a mitad de año. |
| Impacto técnico | Confirmar que la renovación anual usa el precio vigente. |
| Impacto jurídico | Debe estar en el contrato con el plazo de aviso. |
| Responsable de aprobación | Contador (con el propietario) |
| ¿Bloquea el lanzamiento? | No — aplica a contratos anuales; puede resolverse antes del segundo año. |

### C4. Facturación y vencimientos (matriz #5)

| Campo | Detalle |
|---|---|
| Identificador | D-05 |
| Tema | Emisión y vencimiento de facturas |
| Documento afectado | NONIFY-LEG-004, NONIFY-LEG-002 |
| Situación actual | Propuesta: factura mensual el día 1, vencimiento día 10. |
| Opciones disponibles | (a) Propuesta; (b) emisión día 1, vencimiento día 15; (c) factura al recibir el pago. |
| Recomendación | (a) si el contador confirma el circuito de SIFEN; si no, (b) para dar margen. |
| Impacto comercial | Un vencimiento corto presiona al cliente; uno largo demora el cobro. |
| Impacto técnico | Depende de la emisión de comprobantes y del registro de pagos. |
| Impacto jurídico | Debe coincidir con el contrato y la normativa tributaria. |
| Responsable de aprobación | Contador |
| ¿Bloquea el lanzamiento? | Sí. |

---

## D. Resumen para el propietario

| Grupo | Decisiones | Bloquean el lanzamiento |
|---|---|---|
| Propietario | D-04, D-09, D-12, D-13, D-17 | D-04, D-09, D-17 (D-12 y D-13 pueden esperar) |
| Abogado | D-06, D-07, D-08, D-10, D-11, D-15, D-16, D-14, D-18 | Todos salvo D-18, que puede resolverse con contacto de privacidad |
| Contador | D-01, D-02, D-03, D-05 | D-01, D-02, D-05 (D-03 puede esperar) |

**Regla de cierre:** una decisión se considera aprobada solo con nombre, fecha y
texto aprobado. Aprobar la matriz no aprueba los documentos legales.

## E. Paquete para el abogado

Entregar: este documento, `docs/legal/README.md`, los nueve documentos de
`resources/content/legal/`, `REVISION-CONSISTENCIA.md`, `matriz-proveedores.md`,
`referencias-juridicas.md` e `inventario-tratamientos.md`.

Preguntas específicas:

1. Vigencia y articulación de la Ley 7593/2025 con la Ley 6534/2020.
2. Base legal de cada tratamiento y texto de consentimiento.
3. Mecanismo de transferencia internacional por proveedor (art. 19).
4. Cláusulas de responsabilidad, reembolso y modificación: ¿abusivas?
5. Requisitos del DPA con empresas y del acuerdo con comercios.
6. Obligación de designar oficial de protección y procedimiento de brechas (72 h).
7. Retracto y derechos irrenunciables en la contratación a distancia.

## F. Paquete para el contador

Entregar: este documento, `matriz-condiciones-comerciales.md`,
`docs/precios-facturacion.md`, los comprobantes previstos y el contrato.

Preguntas específicas:

1. Emisión de comprobantes electrónicos (SIFEN) y RUC del titular.
2. IVA sobre Gs. 150.000 y Gs. 10.000: ¿se muestran con IVA incluido o discriminado?
3. Facturación del período de prueba (sin cargo), de la baja y de la mora.
4. Plazos fiscales de conservación que condicionan NONIFY-LEG-009.
5. Tratamiento del descuento anual del 10% y de los cupones de comercios.
6. Forma jurídica de contratación (persona física con RUC) antes de firmar contratos.
