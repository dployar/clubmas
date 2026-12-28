# Commercial Launch Decision Package

**Fecha:** 2026-12-21 · **Actualizado:** 2026-12-27 · **Estado:** preparación, sin activaciones.

> Actualización operativa 2026-12-27: `launch-readiness-2026-12-27.md` y matriz final `docs/legal/matriz-final-decisiones-legales.md`. La feature 021 fue fusionada; feature 022 y respaldo Linux están preparados en ramas separadas, sin desplegar.
**Regla:** ningún documento legal se aprueba ni se publica automáticamente;
`approved=false` se mantiene hasta aprobación expresa.

## Estado del PR #14

- Título: `feat(020): commercial readiness preparation`.
- Required checks: todos en verde (Backend, Frontend, E2E, Compose/migraciones/
  Docker, Go vulnerabilities, JavaScript dependencies, Secret scan).
- Conflictos: ninguno (`MERGEABLE`, `CLEAN`).
- Secretos/datos personales: revisión del diff sin claves; solo nombres de
  variables, correos de rol (`hola@`, `beneficios@`, `notificaciones@`) y
  contraseñas ficticias de CI.
- Documentación: coherente con el estado de preparación (rc.5 operativo, sin
  desplegar rc.6).
- Hallazgos críticos: ninguno.
- **Resultado: fusionado** como `00295b5` el 2026-12-21, sin bypass.

## Contenido del paquete

| Documento | Qué resuelve |
|---|---|
| [`legal-decisions-18.md`](legal-decisions-18.md) | Las 18 decisiones completas, agrupadas por propietario, abogado y contador, con impacto y bloqueo |
| [`vpn-decision.md`](vpn-decision.md) | Alternativa A (confirmación escrita) y B (WireGuard manual) |
| [`backup-age-key.md`](backup-age-key.md) | Copia del USB cifrado y prueba de recuperación en otro equipo |
| [`email-operations.md`](email-operations.md) | Prueba con remitente externo, operación de hola@/beneficios@ y evaluación del webhook |
| [`turnstile-validation.md`](turnstile-validation.md) | Instrucciones exactas de la prueba interactiva controlada |
| [`search-console-bing.md`](search-console-bing.md) | Estado verificado y envío del sitemap |
| [`editorial-approval-pack.md`](editorial-approval-pack.md) | Metadata, contenido por referencia y hashes de las 5 páginas |
| [`cloudinary-transfer-decision.md`](cloudinary-transfer-decision.md) | DPA, subprocesadores, EE. UU. y transferencia internacional |
| [`launch-runbook.md`](launch-runbook.md) | Runbook único, código vs configuración, rollback y pilotos |
| `../legal/matriz-decisiones-pendientes.md` | Matriz original de 18 decisiones |

## Bloqueadores reales

1. Aprobación legal (abogado) y fiscal (contador) de los documentos.
2. Resolución de las decisiones que bloquean el contrato (ver resumen legal).
3. VPN administrativa: confirmación de Tailscale o retorno a WireGuard.
4. Copia independiente y verificada de la clave `age`.
5. Prueba de correo desde un remitente externo real.
6. Validación interactiva de Turnstile con token real.
7. Autorización expresa para desplegar rc.6, habilitar captación y crear el
   primer piloto.

## Acciones que requieren intervención del propietario

- Aprobar o delegar las 18 decisiones.
- Entregar los materiales físicos para la copia de la clave `age`.
- Enviar la consulta a Tailscale y elegir alternativa.
- Realizar el challenge de Turnstile en un navegador real.
- Autorizar la prueba de correo externo.
- Aprobar los contenidos editoriales y la publicación legal.
- Autorizar el lanzamiento y el primer piloto.

## Lo que NO se hizo

- No se aprobó ni publicó ningún documento legal.
- No se contrató ningún servicio (ni Standard de Tailscale ni otro proveedor).
- No se migró la VPN.
- No se copió la clave `age` a ningún destino.
- No se envió correo a remitentes externos ni prospección.
- No se habilitó la captación comercial.
- No se creó ningún cliente real.
- No se activó GA4.
- No se creó el tag rc.6 ni se desplegó por cambios documentales.

## Dictamen

- **Técnico:** GO para mantener la operación y preparar el lanzamiento.
- **Comercial:** NO-GO hasta cerrar los bloqueadores legales, de VPN, backup,
  correo y Turnstile.
- **Siguiente paso:** propietario + abogado + contador revisan las 18 decisiones;
  en paralelo se ejecutan las pruebas de backup, correo y Turnstile.
