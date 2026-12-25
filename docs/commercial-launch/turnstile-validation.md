# Validación interactiva de Turnstile

**Fecha:** 2026-12-21 · **Estado:** parcial. Token inválido ya probado
(`invalid-input-response`); **token válido, reutilización, expiración, hostname,
móvil y accesibilidad pendientes de evidencia**.

Widget: “Nonify Public Forms” para `nonify.app`. El servidor valida en
`handlers/public/leads.go` (`verifyTurnstile` → Siteverify con `secret`,
`response` y `remoteip`) solo cuando existen ambas claves. Sin claves, el
formulario no exige desafío: eso es aceptable únicamente en desarrollo local.

## Reglas de la prueba

- No solicitar al propietario que copie tokens ni secretos.
- No habilitar la captación comercial pública para probar.
- Usar un entorno controlado (local/staging) o el mecanismo de prueba
  autorizado. Ningún prospecto real.
- El token nunca se imprime, registra ni se muestra: se mantiene en memoria del
  navegador/script y se descarta.
- No afirmar “Turnstile validado” hasta completar la evidencia.

## Parte 1 — Prueba controlada con claves de prueba oficiales

Cloudflare publica claves ficticias (documentadas en
<https://developers.cloudflare.com/turnstile/troubleshooting/testing/>):

| Sitio | Secreto | Resultado esperado |
|---|---|---|
| `1x00000000000000000000AA` | `1x0000000000000000000000000000000AA` | Éxito |
| `2x00000000000000000000AB` | `2x0000000000000000000000000000000AA` | Falla |
| `1x00000000000000000000AA` | `3x0000000000000000000000000000000AA` | `timeout-or-duplicate` |

Procedimiento en un `.env` local (nunca en producción):

1. Definir `TURNSTILE_SITE_KEY` y `TURNSTILE_SECRET_KEY` con la primera fila.
2. Levantar la app local y abrir el formulario de demo en un navegador real.
3. Completar el formulario con datos ficticios y enviar.
4. Verificar que el lead ficticio se crea una vez y que el correo se encola.
5. Repetir con la segunda fila: debe rechazar con el mensaje antispam.
6. Repetir con la tercera fila: debe rechazar por token ya usado.
7. Borrar el lead ficticio y el `.env` de prueba; no dejar datos.

Esta parte valida el cableado cliente/servidor, no la cuenta real.

## Parte 2 — Prueba interactiva con la cuenta real (autorizada)

**Intervención humana necesaria:** el challenge real puede requerir un clic. En
navegador automatizado no se emitió token; no insistir con automatización.

Preparación:

1. Elegir un entorno controlado con las claves reales del widget y el hostname
   autorizado (`nonify.app` o el host de staging registrado). No usar datos de
   clientes.
2. Confirmar que la captación pública no se está anunciando.
3. Acordar fecha, navegador y persona que completa el challenge. El operador
   observa; no pide el token.

Pasos:

1. Abrir el formulario en un navegador real de escritorio (Chrome/Firefox).
2. Completar el formulario con datos ficticios.
3. Resolver el challenge si aparece.
4. Enviar y verificar:
   - [ ] **Token válido:** el servidor acepta, se crea el lead y se encola el
         correo. Evidencia: ID del lead ficticio y respuesta de la app.
   - [ ] **Validación server-side:** el request llega a Siteverify (log del
         servidor sin token); un token ausente o inválido se rechaza.
5. **Reutilización:** con el mismo formulario, reenviar el token en memoria
   (script Playwright/curl local que lo intercepta sin imprimirlo). Debe fallar
   con `timeout-or-duplicate` (la detección de reuso es eventualmente
   consistente: esperar unos segundos).
6. **Expiración:** obtener un token, esperar más de 300 segundos sin recargar y
   enviar. Debe fallar con `timeout-or-duplicate`. Repetir con el widget
   refrescado: debe funcionar.
7. **Hostname:** con las claves reales, verificar que el widget está configurado
   para el hostname correcto y que un hostname no autorizado no obtiene token.
   Las claves de prueba siempre devuelven `example.com`: el hostname real solo se
   prueba con claves reales.
8. **Móvil:** repetir el envío exitoso en iOS Safari y Android Chrome, con el
   mismo entorno controlado.
9. **Accesibilidad:** verificar foco, etiqueta y mensaje de error con teclado y
   lector de pantalla; el widget debe ser operable y el error antispam legible.

Registrar por cada prueba: fecha, entorno, navegador/SO, resultado, ID ficticio,
captura sin token ni datos personales. Borrar los datos ficticios al terminar.

## Criterio de cierre

Turnstile se considera validado solo cuando las casillas de token válido,
reutilización, expiración, hostname, validación server-side, móvil y
accesibilidad tienen evidencia fechada. Hasta entonces el estado es
“implementado y parcialmente probado”.
