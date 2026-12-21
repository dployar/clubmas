# Correo operativo: prueba externa y atención de buzones

**Fecha:** 2026-12-21 · **Estado:** recepción confirmada por API; prueba con
remitente externo real pendiente.

## Estado actual (no repetir pruebas internas)

- Envío: dominio `nonify.app` verificado en Resend (región `sa-east-1`),
  SPF/DKIM activos, DMARC `p=none`. Remitente de la aplicación:
  `notificaciones@nonify.app`.
- Recepción: MX `receive-sae1.forge.rmta.net`. La API de recepción de Resend
  lista mensajes recibidos en `hola@nonify.app` y `beneficios@nonify.app`
  (mensajes de prueba ya verificados).
- No existe webhook `email.received` ni endpoint de recepción en la aplicación.
- No se contrata otro proveedor. Nonify no es un cliente de correo completo.

## Prueba con remitente externo real

**Precondición:** autorización del propietario y un remitente externo que no sea
`@nonify.app` (por ejemplo, una cuenta personal del propietario en otro proveedor).

1. Enviar desde el remitente externo a `hola@nonify.app` con:
   - Asunto: `[PRUEBA EXTERNA] Recepción Nonify <fecha>`
   - Cuerpo: un identificador único (`NONIFY-EXT-<fecha>-<aleatorio>`).
   - `Reply-To`: una dirección externa distinta, para probar que se conserva.
2. Confirmar recepción en el dashboard o por API de Resend (no imprimir secretos).
3. Verificar:
   - [ ] **Recepción**: el mensaje aparece en la lista.
   - [ ] **Lectura**: el cuerpo y los adjuntos se leen correctamente.
   - [ ] **Destinatario**: el encabezado `To` es `hola@nonify.app`.
   - [ ] **Reply-To**: el encabezado enviado se conserva.
   - [ ] **Respuesta**: responder desde el canal operativo y confirmar que llega
         al remitente externo (probar tanto responder a `Reply-To` como escribir a
         `hola@` desde `notificaciones@`).
   - [ ] **Trazabilidad**: guardar `Message-ID`, fecha, remitente, destinatario y
         resultado; sin datos personales innecesarios.
4. Repetir una vez con `beneficios@nonify.app`.
5. Borrar o archivar los mensajes de prueba según la política de conservación.

No se declara el correo “operativo con externos” hasta completar esta evidencia.

## Procedimiento operativo de los buzones

| Buzón | Uso previsto | Responsable | Primera respuesta |
|---|---|---|---|
| `hola@nonify.app` | Consultas generales, comercios, prensa, privacidad | Operador comercial | 2 días hábiles |
| `beneficios@nonify.app` | Beneficios, colaboradores, reclamos de canje | Operador de beneficios | 2 días hábiles |

**Triaje diario (lunes a viernes, horario de Asunción):**

1. Revisar ambos buzones. No reenviar correos con datos personales a cuentas
   personales ni reenviarlos fuera de la organización.
2. Clasificar: consulta comercial, soporte de empresa, soporte de colaborador,
   comercio, reclamo, privacidad/derechos, facturación, spam.
3. Responder con plantilla y registrar el caso (fecha, remitente, categoría,
   estado, responsable) sin guardar datos innecesarios.
4. Escalar:
   - facturación → contador;
   - reclamo legal o de derechos → abogado;
   - incidente de seguridad → runbook de incidentes (inmediato);
   - sospecha de fraude de cupón → administración de la plataforma.
5. Cerrar cuando se respondió y resolvió; conservar solo lo necesario.

**Plantilla base:**

> Hola [nombre]:
>
> Recibimos tu mensaje sobre [tema]. [Respuesta concreta o pedido de datos
> mínimos]. Si es un reclamo, registramos el caso [ID interno] y respondemos en
> un plazo de [plazo].
>
> Gracias, Equipo Nonify.

**Reglas:** no pedir contraseñas, códigos de cupón completos ni datos de tarjeta
por correo; no prometer SLA no aprobado; no responder desde direcciones
personales; copiar al propietario en temas legales.

## ¿Aporta valor el webhook `email.received`?

| Criterio | Evaluación |
|---|---|
| Beneficio | Crear tickets automáticamente, reenviar a un buzón humano, responder entre hola@ y beneficios@, medir tiempos. |
| Costo | Endpoint HTTPS, verificación de firma (`whsec_…`), almacenamiento del mensaje, retención, controles de seguridad, pruebas y mantenimiento. |
| Requisito previo | Especificación independiente, base legal para procesar el contenido de correos y un sistema de tickets. |
| Volumen actual | Bajo: lectura manual por dashboard/API alcanza. |
| Recomendación | **No implementar ahora.** Reevaluar cuando el volumen supere ~30 mensajes/semana o exista un sistema de soporte. Si se implementa: verificar firma, no confiar en el cuerpo, límite de tamaño, sanitizar adjuntos, registrar sin secretos y borrar según retención. |

No se implementa procesamiento automático de correos sin esa especificación y
sus controles de seguridad.
