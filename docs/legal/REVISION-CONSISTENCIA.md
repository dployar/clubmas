# Revisión de consistencia legal y comercial

**Fecha**: 2026-12-17 · **Alcance**: los nueve documentos legales de Nonify y las condiciones
aprobadas por el propietario.
**Naturaleza**: revisión técnica de coherencia, **no** un dictamen jurídico.

## 1. Condiciones comerciales verificadas contra los documentos

| Condición aprobada | Privacidad | Términos | Contrato | Comercios | DPA | Resultado |
|---|---|---|---|---|---|---|
| Gs. 150.000 + IVA mínimo, 15 incluidos | n/a | §5 | §5 | n/a | n/a | Consistente |
| Gs. 10.000 + IVA adicional | n/a | §5 | §5 | n/a | n/a | Consistente |
| Facturación por habilitado y mes completo | n/a | §5 | §5 | n/a | n/a | Consistente entre documentos; **verificar implementación** |
| 10% anual | n/a | §5 | §5 | n/a | n/a | Consistente |
| Protección 12 meses | n/a | §5 | §5 | n/a | n/a | Consistente |
| Prueba 30 días sin conversión | §? (no aplica) | §6 | §4 | n/a | n/a | Consistente |
| Cancelación al final del período | n/a | §8 | §7 | n/a | n/a | Consistente; preaviso pendiente |
| Sin reembolsos salvo obligación | n/a | §9 | §8 | n/a | n/a | Consistente; revisar frente a consumidores |
| Comercios gratis en lanzamiento | n/a | §10 | §11 | §3 | n/a | Consistente |
| Renovación solo expresa | n/a | §7 | §6 | n/a | n/a | Consistente |
| Sin débito automático presumido | n/a | §7 | §6 | n/a | n/a | Consistente |

## 2. Contradicciones y brechas entre documentos

| ID | Severidad | Ubicación | Hallazgo | Recomendación |
|---|---|---|---|---|
| L1 | **ALTA** | DPA §12; Conservación §4; Términos §17; Contrato §16 | Se promete devolución/eliminación al terminar, pero no existe mecanismo de exportación ni eliminación automática. | No firmar estas cláusulas hasta implementar el mecanismo, o redactarlas como obligación con plazo condicionada a herramienta. |
| L2 | **ALTA** | DPA §5; Hallazgos T3 | Se propone notificar incidentes en 48 h, pero no hay gestión de incidentes implementada. | Definir runbook y responsable antes de publicar el DPA. |
| L3 | **ALTA** | Contrato §5; Términos §5; Billing | La facturación por “colaborador habilitado” y mes completo está aprobada; no se verificó que el cálculo implementado la aplique exactamente. | Prueba de facturación contra los casos: alta, baja, reactivación, anual. |
| L4 | **ALTA** | Términos §15; Contrato §15; Ley 1334/1998 art. 28 | El tope de responsabilidad puede ser abusivo frente a consumidores (comercios o personas usuarias). | Revisar con abogado; distinguir B2B de consumidor y preservar derechos irrenunciables. |
| L5 | **ALTA** | Términos §9; Contrato §8; Ley 4868/2013 art. 30; Ley 1334/1998 art. 26 | La política de no reembolso puede chocar con el derecho de retracto en contratación a distancia cuando el consumidor sea una persona física. | Informar retracto y excepciones; no limitar derechos irrenunciables. |
| L6 | **ALTA** | Privacidad §11; Subprocesadores §3; DPA §7 | Se reconocen transferencias internacionales, pero no hay mecanismo contractual ni evaluación de adecuación documentada. | Obtener contratos de proveedores y evaluar base de transferencia con abogado. |
| L7 | **ALTA** | Privacidad §9; Conservación §2 | Los plazos son propuestas y no están implementados; se afirma el principio pero no el proceso. | Implementar job de eliminación y aprobar plazos antes de publicar. |
| L8 | **MEDIA** | Privacidad §12; DPA §9 | Se da un canal de derechos pero no se describe verificación de identidad ni procedimiento de respuesta. | Documentar procedimiento y registro de solicitudes. |
| L9 | **MEDIA** | Términos §18; Contrato §17 | Las modificaciones podrían ser unilaterales sin derecho de terminación explícito. | Añadir aviso mínimo y derecho a cancelar sin penalidad si no se aceptan. |
| L10 | **MEDIA** | Contrato §5; Términos §5 | Faltan fecha de corte, medios de pago, vencimientos y mora. | Aprobar la matriz de decisiones pendientes. |
| L11 | **MEDIA** | Privacidad §13 | “Cookies de sesión seguras” depende de la configuración del entorno; en `.env.example` el valor de desarrollo es no seguro. | Afirmar solo lo verificado en producción; documentar la configuración. |
| L12 | **MEDIA** | Términos §4; DPA §5 | La obligación de informar a colaboradores recae en la empresa, pero no hay recordatorio ni control en el producto. | Añadir aviso al administrador antes de invitar. |
| L13 | **MEDIA** | Privacidad §14 | Se dice que no se recopilan datos de menores, pero no hay verificación de edad. | Restringir a mayores de 16 o implementar control. |
| L14 | **MEDIA** | Subprocesadores | Varias regiones y garantías están NO VERIFICADAS. | Completar con documentación oficial de cada proveedor. |
| L15 | **MEDIA** | Referencias jurídicas; Privacidad §4 | La Ley 7593/2025 está publicada; su vigencia y reglamentación deben confirmarse. | Dictamen profesional de entrada en vigor. |
| L16 | **BAJA** | Términos §19; Contrato §18 | Se propone jurisdicción de Asunción; el consumidor puede tener fuero propio imperativo. | Mantener salvedad de normas imperativas. |
| L17 | **BAJA** | Contrato §1; Términos §1 | El prestador es una persona física con RUC; la facturación e IVA requieren revisión fiscal. | Validar con contador antes de firmar. |
| L18 | **BAJA** | Cookie policy §3 | La tabla de cookies depende del entorno y de si Cloudflare actúa como proxy. | Generar la tabla desde la configuración real antes de publicar. |

## 3. Afirmaciones sin respaldo técnico

- “Auditoría” completa de accesos de administradores: `audit_logs` existe, pero no se verificó su cobertura.
- “Cifrado de contraseñas”: verificado por el uso del hash del framework.
- “Rate limiting”: existe en rutas sensibles; no es una garantía universal.
- “TLS en producción”: documentado en el despliegue.
- “Aislamiento multiempresa”: cubierto por pruebas de tenancy.

## 4. Obligaciones que Nonify todavía no puede cumplir

1. Notificación de incidentes.
2. Exportación y eliminación al terminar.
3. Política de conservación aplicada automáticamente.
4. SLA/soporte con horarios.
5. Backups externos durables y restauración verificada.
6. Registro de aceptación de términos por versión.
7. Gestión de derechos de titulares con procedimiento.
8. Evaluación de transferencias internacionales.

## 5. Cláusulas potencialmente abusivas (para revisión jurídica)

- Tope de responsabilidad (Términos §15, Contrato §15).
- Exclusión de reembolsos (Términos §9, Contrato §8).
- Modificación unilateral de condiciones (Términos §18, Contrato §17).
- Renovación automática sin plazo de preaviso definido (Contrato §6–§7).
- Conservación de datos tras terminar sin exportación garantizada (Términos §17, DPA §12).

## 6. Fuentes consultadas

Consulta realizada el **2026-12-17** con las herramientas disponibles: Ley 7593/2025 (Gaceta
Oficial 287, SILPy, Poder Judicial), Ley 4868/2013 (Digesto, WIPO Lex), Ley 1334/1998 (Digesto,
BACN, CONATEL). Ver `referencias-juridicas.md`.

## 7. Conclusión

Los documentos son internamente coherentes en precios, prueba, cancelación y comercios. Las
brechas principales son **no contractuales**: exportación/eliminación, incidentes, transferencias y
verificación de facturación. No deben publicarse ni firmarse sin resolverlas y sin dictamen de un
abogado paraguayo.
