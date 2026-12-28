# Runbook de lanzamiento comercial

**Fecha:** 2026-12-21 · **Actualizado:** 2026-12-27 · **Versión:** preparación, sin ejecutar.

> Actualización 2026-12-27: PR #16 fusionado; feature 022 implementada en rama con PR pendiente; respaldo Linux/Droplet preparado sin instalar; R2 bloqueado por code 10042. Ver `launch-readiness-2026-12-27.md`.
**Regla:** ninguna acción de este runbook se ejecuta sin autorización del
propietario. No crear clientes reales ni activar captación en esta fase.

Leyenda de tipo:
`C` = cambio de código · `CFG` = configuración/panel · `OPS` = operación manual ·
`EXT` = depende de terceros o aprobación externa.

## 0. Puerta de entrada (GO/NO-GO)

- [ ] PR #14 fusionado (hecho: `00295b5`, 2026-12-21).
- [ ] Documentos legales aprobados por abogado y propietario.
- [ ] Decisiones de la matriz #1–#18 resueltas o diferidas por escrito.
- [ ] VPN administrativa definida (Tailscale con confirmación o WireGuard).
- [ ] Copia de la clave `age` verificada.
- [ ] Correo externo probado.
- [ ] Turnstile validado con token real.
- [ ] Autorización expresa para el lanzamiento y para crear el primer piloto.

Si alguna casilla bloqueante falta: **NO-GO**; se mantiene rc.5 operativo.

## 1. Aprobación legal (`EXT`)

- [ ] El abogado revisa los nueve documentos y la matriz de 18 decisiones.
- [ ] El contador revisa precios, IVA, comprobantes y conservación.
- [ ] El propietario aprueba el texto completo de cada documento.
- [ ] Se registra nombre, fecha y versión aprobada en `resources/content/legal/index.json`.
- Criterio de salida: documentos con `approved=true`, `approved_by` y `approved_at`.
- Rollback: volver a `approved=false` (no se publica nada).

## 2. Activación de documentos legales (`C` + `CFG`)

- [ ] Cambiar `approved` a `true` en `resources/content/legal/index.json` (solo los aprobados).
- [ ] En el panel de administración, sumar `privacy` y `terms` a `published_pages`.
- [ ] Verificar `/privacidad` y `/terminos` responden 200 e indexables.
- [ ] Verificar que los no aprobados siguen 404.
- Rollback: quitar las claves de `published_pages` (efecto inmediato).

## 3. Activación editorial (`CFG`, `/precios` también `C`)

- [ ] Propietario aprueba `editorial-approval-pack.md`.
- [ ] Sumar `commercial` y `resources` en `published_pages`.
- [ ] `/precios`: si se autoriza indexar, cambiar `Approved` a `true` en
  `services/site/seo.go` y sumar `pricing`; requiere build y despliegue.
- [ ] Artículos: `approved=true` en `resources/content/recursos/index.json`.
- [ ] Verificar `/empresas`, `/comercios`, `/colaboradores`, `/recursos` y cada artículo.
- Rollback: quitar claves y volver a `Approved=false`.

## 4. Actualización de sitemap (`CFG`, automático)

- [ ] Confirmar que `sitemap.xml` solo incluye páginas `Indexable && Sitemap`.
- [ ] No incluir legales no aprobadas, `/precios` noindex ni rutas privadas.
- [ ] Enviar el sitemap a Search Console y Bing (`search-console-bing.md`).
- Rollback: el sitemap se recalcula al despublicar; reenviarlo.

## 5. Validación de formularios (`OPS` + `CFG`)

- [ ] Home y `/contacto` con datos ficticios; captación no anunciada.
- [ ] Turnstile: completar `turnstile-validation.md` (token válido, reuso,
  expiración, hostname, server-side, móvil, accesibilidad).
- [ ] Honeypot, deduplicación de 10 minutos y consentimiento de marketing.
- [ ] Lead ficticio visible en `/admin/leads`; correo encolado.
- [ ] Borrar el lead y los correos ficticios.
- Rollback: no publicar las páginas comerciales y dejar Turnstile solo con claves de prueba en local.

## 6. Correo operativo (`CFG` + `OPS`)

- [ ] Prueba con remitente externo real (`email-operations.md`).
- [ ] `hola@` y `beneficios@` recibidos, leídos, identificados, respondidos y trazados.
- [ ] Procedimiento de triaje acordado y responsable asignado.
- [ ] MX/SPF/DKIM/DMARC sin cambios; no contratar otro proveedor.
- Rollback: mantener `notificaciones@` para envíos; la recepción no se desactiva sin decisión.

## 7. Turnstile (`CFG` + `OPS`)

- [ ] Claves reales presentes en el entorno (sin imprimirlas).
- [ ] Hostname del widget correcto.
- [ ] Token válido aceptado server-side.
- [ ] Reutilización y expiración rechazadas (`timeout-or-duplicate`).
- [ ] Móvil y accesibilidad verificados.
- Rollback: no existe bypass; si falla, no habilitar captación y mantener el formulario en entorno controlado.

## 8. Captación comercial (`CFG`)

- [ ] Privacidad publicada y correo operativo.
- [ ] Páginas comerciales publicadas solo si están aprobadas.
- [ ] Política de marketing: consentimiento separado y no preseleccionado.
- [ ] Ningún correo de prospección enviado sin autorización.
- Rollback: despublicar páginas y desactivar campañas; los leads existentes se conservan según política.

## 9. Onboarding (`OPS`)

Procedimiento base: `docs/commercial-readiness/onboarding.md`.

- [ ] Empresa piloto: alta de organización, administrador, colaboradores, plan y trial.
- [ ] Verificar correo de invitación y acceso del colaborador.
- [ ] Comercio aliado: alta, sucursales, operadores, beneficios y validación de cupón.
- [ ] Verificar canje único y reporte.
- Rollback: suspender la organización/comercio y desactivar el acceso; no borrar datos sin autorización.

## 10. Facturación (`OPS`)

- [ ] Contador confirma SIFEN, IVA y comprobantes.
- [ ] Probar alta, baja, reactivación, anual y mora en entorno de prueba.
- [ ] No emitir factura real sin aprobación fiscal.
- Rollback: no emitir; corregir antes de cobrar.

## 11. Soporte (`OPS`)

- [ ] Buzones `hola@` y `beneficios@` operativos.
- [ ] Plantillas, horario, responsable y escalamiento definidos.
- [ ] Canal para incidentes de seguridad.
- Rollback: derivar a `hola@` y avisar al propietario.

## 12. Pruebas finales (`OPS`)

- [ ] Suite completa en verde (backend, frontend, E2E, migraciones, seguridad).
- [ ] Smoke en producción: `/`, `/precios`, `/preguntas-frecuentes`, `/contacto`, `/up`.
- [ ] Páginas publicadas: 200, canonical, robots, JSON-LD, sin GA4.
- [ ] Aislamiento multiempresa y canje concurrente cubiertos por tests.
- [ ] Backup reciente (<48 h) y restauración verificada.
- Criterio: todo en verde; cualquier fallo detiene el lanzamiento.

## 13. Rollback general

Disparadores: error 5xx sostenido, pérdida de acceso, fuga de datos,
imposibilidad de cobrar o de validar cupones.

1. Despublicar páginas comerciales/legales desde `published_pages` (CFG).
2. Revertir el despliegue con `docker/scripts/rollback-production.sh` o el
   manifiesto anterior (`compose.env.previous`). El esquema de base no se revierte solo.
3. Restaurar backup verificado solo con autorización específica.
4. Comunicar al propietario y a los clientes afectados según el runbook de incidentes.
5. Registrar fecha, causa, evidencia y decisión.

## 14. Primera empresa piloto (`OPS`, requiere autorización)

- [ ] Contrato y documentos aprobados.
- [ ] Alta en el panel administrativo con datos reales autorizados.
- [ ] Trial o plan acordado; facturación inicial validada.
- [ ] Capacitación al administrador y grupo de colaboradores.
- [ ] Métricas iniciales y fecha de revisión.
- No se crea ningún cliente real sin esta autorización.

## 15. Primer comercio aliado (`OPS`, requiere autorización)

- [ ] Acuerdo de comercio aprobado.
- [ ] Alta, sucursales, operadores y beneficios cargados.
- [ ] Prueba de cupón real de punta a punta con un colaborador piloto.
- [ ] Confirmación de que el descuento lo financia el comercio.
- No se crea ningún comercio real sin esta autorización.

## 16. Resumen: código vs configuración

| Acción | Tipo | Nota |
|---|---|---|
| Aprobar y publicar documentos legales | C + CFG | `index.json` + `published_pages` |
| Publicar páginas comerciales | CFG | `published_pages` |
| Indexar `/precios` | C + CFG | `Approved` en `seo.go` + `pricing` |
| Aprobar artículos de recursos | C + CFG | `index.json` + `resources` |
| Sitemap | CFG | Automático por gates |
| Prueba de correo | CFG + OPS | Sin cambios de código |
| Turnstile | CFG + OPS | Claves ya previstas |
| Captación | CFG | Sujeta a legal y correo |
| Onboarding / facturación / soporte | OPS | Panel y procesos |
| Pilot empresa / comercio | OPS | Requiere autorización |
| Rollback general | OPS + CFG | Scripts existentes |

## 17. Bloqueadores reales

1. Aprobación legal y fiscal.
2. Decisión de VPN/licencia Tailscale.
3. Copia verificada de la clave `age`.
4. Token real de Turnstile.
5. Prueba de correo desde remitente externo.
6. Autorización para desplegar rc.6 y para crear el primer piloto.

## 18. Acciones que requieren al propietario

- Aprobar textos legales y editoriales.
- Elegir las 18 decisiones o delegarlas.
- Elegir A/B de VPN y enviar la consulta a Tailscale.
- Entregar el USB y la segunda máquina para la prueba de la clave.
- Autorizar la prueba externa de correo y la de Turnstile.
- Autorizar el despliegue, la captación y el primer piloto.
