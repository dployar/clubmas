# Cloudinary: DPA, subprocesadores y transferencia internacional

**Fecha:** 2026-12-21 · **Estado:** decisión pendiente. No se habilitan nuevos
tratamientos de imágenes personales hasta aprobación legal. `approved=false`.

## Hechos verificados (documentación pública)

| Tema | Dato | Fuente |
|---|---|---|
| DPA | Existe DPA público, actualizado 2026-06-01 | <https://cloudinary.com/gdpr/dpa> (PDF junio 2026) |
| Partes | Cloudinary Ltd. o la subsidiaria desde la que se contrata; el cliente es responsable/encargado y Cloudinary es encargado | Texto del DPA |
| Subprocesadores | Lista pública; incluye AWS y Google Cloud (hosting), CloudFront, Akamai, Cloudflare y Fastly (CDN), y otros servicios (Snowflake, SendGrid, Zendesk, Intercom, Datadog) | <https://cloudinary.com/trust/subprocessors> |
| Ubicación de datos | AWS: EE. UU.; entornos UE/APAC solo para clientes enterprise. CDN: global | Lista de subprocesadores |
| Transferencias | SCC de la UE (módulos 2 y 3) y certificación EU-U.S. Data Privacy Framework de Cloudinary Inc. | DPA / trust page |
| Notificación | 10 días de aviso para nuevos subprocesadores, con derecho de objeción | DPA §5 |
| Región del servicio | EE. UU. por defecto; el plan Free no permite elegir región | Informe comercial 020 |
| Retención/borrado | Borrado inmediato y permanente con `invalidate: true`; copias CDN hasta 30 días sin invalidar; versiones de backup persisten hasta borrarse | Informe comercial 020 |
| Entrega | `authenticated` con URL firmada de corta duración; la app ya la usa con `Cache-Control: private` | Implementación 019 |

Referencias: <https://cloudinary.com/trust> · <https://cloudinary.com/gdpr/dpa> ·
<https://cloudinary.com/trust/subprocessors>

## Lo que NO está probado

- Que el DPA esté **incorporado contractualmente a la cuenta utilizada** (orden de
  compra, términos aceptados al crear la cuenta o acuerdo firmado). La existencia
  de un DPA público no equivale a aceptación contractual.
- Que la cuenta real tenga plan/región concreta documentada (Free = EE. UU. por defecto).
- Que las garantías (SCC/DPF) cubran todos los subprocesadores y el flujo concreto.
- Que la retención/borrado efectivos coincidan con lo publicado para los recursos reales.

## Decisión requerida

**¿Se autoriza el procesamiento de imágenes personales (avatares de usuarios y
organizaciones) en Cloudinary con almacenamiento en EE. UU., sujeto a SCC/DPF,
antes de la aprobación legal?**

| Opción | Descripción | Impacto |
|---|---|---|
| A. Aprobar con garantías documentadas | Abogado valida SCC/DPF, el DPA aplicable y la evaluación de la Ley 7593/2025 art. 19; se documenta por proveedor | Habilita avatares personales; requiere dictamen y registro |
| B. Restringir a imágenes no personales | Solo logos públicos de comercios; avatares personales por almacenamiento local o imagen por defecto hasta aprobación | Permite operar hoy; limita personalización |
| C. Cambiar de proveedor o región | Migrar a proveedor/región con garantías más claras (UE/APAC requiere plan enterprise) | Costo y migración; no se contrata nada ahora |
| D. Deshabilitar imágenes persistentes | `AVATARS_DRIVER=memory` o imagen por defecto | Pierde avatares al reiniciar; peor experiencia |

**Recomendación:** B ahora (solo logos públicos, sin imágenes personales nuevas);
A solo con dictamen del abogado. No aprobar el DPA por conveniencia técnica.

## Impactos

- **Comercial:** tener avatares personales mejora la experiencia, pero no es un
  requisito para lanzar. Una empresa grande puede auditar transferencias.
- **Técnico:** no requiere código para B; A requiere documentar subprocesadores y
  retención; C requeriría migración y re-subida de imágenes.
- **Jurídico:** Alto. Transferencia internacional de datos personales a EE. UU.;
  el DPA público no demuestra por sí solo el contrato con la cuenta.

## Acciones preparadas (no ejecutadas)

1. Obtener evidencia contractual de la cuenta (factura/orden/términos aceptados).
2. Adjuntar DPA, lista de subprocesadores y fecha de consulta al expediente legal.
3. Redactar para NONIFY-LEG-006 y NONIFY-LEG-008 (propuesta, sin aplicar):
   “Cloudinary Ltd. opera como subencargado de imágenes. El almacenamiento por
   defecto se realiza en Estados Unidos. Se aplican el DPA de Cloudinary, las
   Cláusulas Contractuales Tipo de la UE y, cuando corresponde, el Marco de
   Privacidad de Datos UE-EE. UU. La lista de subprocesadores está disponible en
   https://cloudinary.com/trust/subprocessors. La región efectiva y la retención
   se verifican con el proveedor antes de habilitar imágenes personales.”
4. Revisar con el abogado la evaluación de transferencia y el derecho de objeción
   a nuevos subprocesadores.
5. Mantener `approved=false` y no habilitar avatares personales hasta aprobación.

## Responsables

| Rol | Responsabilidad |
|---|---|
| Propietario | Decidir B/A/C/D y autorizar la habilitación |
| Abogado | Evaluar DPA, SCC/DPF y Ley 7593/2025 art. 19 |
| Operador técnico | Verificar cuenta, región, retención y borrado sin exponer secretos |

**¿Bloquea el lanzamiento?** No para operar sin avatares personales. Sí para
publicar cláusulas de transferencia o habilitar imágenes personales.
