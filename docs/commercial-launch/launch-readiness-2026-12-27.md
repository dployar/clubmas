# Nonify — Estado de preparación comercial (actualización 2026-12-27)

**Alcance:** preparación, sin despliegue ni activaciones. No aprueba documentos legales ni contratos.
La matriz de seguimiento de las 18 decisiones está en `docs/legal/matriz-final-decisiones-legales.md`.

## 1. Producto y features

| Ítem | Estado | Evidencia / nota |
|---|---|---|
| Feature 021 — aceptación legal y consentimientos | **VERIFICADO / FUSIONADO** | PR #16 fusionado en `main` (`ce35947`); 7/7 checks verdes; 22 casos E2E; documentos reales `approved=false` |
| Representación contractual explícita | **FUSIONADO** | PR #18 integrado en `7c9b8c4`; autorización explícita, historial y revocación no retroactiva. Validación jurídica pendiente. |
| Feature 022 — ciclo comercial y facturación | **EN VERIFICACIÓN / PR #17** | Capacidad contratada reutilizable, aniversario, prueba 30 días, anual/complemento, cancelación programada, mora parametrizada, pagos/conciliación/ajustes, exportación; reglas fiscales/jurídicas siguen pendientes |
| Feature 020 / lanzamiento comercial | **FUSIONADO** | PR #14 en `main` (`00295b5`); textos legales/publicaciones siguen bloqueados |
| MCP nativo | **NO INTEGRADO** | Fuera de alcance; sin cambios |

## 2. Decisiones comerciales adoptadas como diseño

- Moneda PYG; mínimo Gs. 150.000 + IVA con 15 incluidos; adicional Gs. 10.000 + IVA.
- Prueba de 30 días exactos, sin conversión automática ni cargos.
- Capacidad contratada reutilizable: 15 incluidos como capacidad del plan; adicional contratada explícitamente; reemplazos sin nuevo cargo; reducciones al período siguiente.
- Ciclo por aniversario de contratación (con `day_1` configurable por compatibilidad); sin prorrateo diario.
- Anual anticipado con 10% de descuento, protección 12 meses y complementario por meses restantes incluyendo mes de activación.
- Renovación exclusivamente expresa; cancelación programada al fin del período conservando acceso; sin devolución automática salvo obligación.
- Mora 10/30 días disponible solo como parámetro `pending`; no activada como cláusula definitiva.
- Comprobante interno no fiscal; IVA 10% es parámetro ilustrativo de pruebas/configuración, no aprobación fiscal.

## 3. Decisiones jurídicas y fiscales pendientes

Siguen pendientes D-04, D-05, D-06, D-07, D-08, D-09, D-10, D-11, D-14, D-15, D-16 y la validación
fiscal de IVA/SIFEN/RUC/timbrado; ver matriz final. **Ningún documento real fue aprobado**.

## 4. Operación e infraestructura

| Ítem | Estado | Detalle |
|---|---|---|
| Backups desde Windows/WSL | **PARCIAL / NO CONFIABLE COMO ÚNICO** | 26/12 generado y verificado; 27/12 abortado (`0xC000013A`); host apagado a horario y dependencia de Docker/WSL; `BACKUP_STALE.txt` no detecta ejecuciones que no inician |
| Backups Linux/Droplet | **PREPARADO, NO INSTALADO** | Scripts streaming `pg_dump 18` → `age`, systemd con `Persistent=true`, límites, usuario dedicado, PGPASSFILE, TLS, manifiesto, upload verificado, healthcheck independiente, restore-verify |
| Destino externo | **BLOQUEADO** | R2 API responde HTTP 403 / code 10042: “Please enable R2 through the Cloudflare Dashboard.” Sin bucket creado, sin habilitar R2, sin facturación aceptada |
| Retención D-11 | **PENDIENTE** | Propuesta 30 diarios/12 semanales/12 mensuales; no se activa eliminación automática |
| Monitoreo | **PREPARADO** | `check-backup-health.sh` independiente del generador; opcional healthcheck externo por URL sin costo; marcador de restauración verificada |
| VPN administrativa | **PENDIENTE DE DECISIÓN** | Tailscale Personal en uso con SSH y recuperación pública restringida; WireGuard preparado como alternativa B; no se migró ni se contrató Standard |
| Clerk/Cloudflare/otros proveedores | **SIN CAMBIOS** | No se repitieron auditorías; Cloudflare zone `nonify.app` activa; R2 no habilitado |
| Resend | **PENDIENTE PRUEBA EXTERNA** | No se enviaron correos externos de prueba en esta pasada |
| Turnstile | **PENDIENTE TOKEN REAL** | No se validó con token real en navegador |
| Cloudinary | **SIN CAMBIOS** | Sin nueva migración de assets ni cambios de cuenta |
| Publicación editorial/legal | **BLOQUEADA** | `approved=false`; sin captación ni clientes reales |
| Onboarding empresa/comercio | **PROCEDIMIENTO PREPARADO** | `docs/commercial-readiness/onboarding.md`, sin ejecutar altas reales |
| Soporte (`hola@`, `beneficios@`) | **PENDIENTE VERIFICACIÓN OPERATIVA** | Sin prueba nueva de recepción/remisión externa |
| Procedimiento de contratación | **PREPARADO/DEPENDIENTE LEGAL** | Requiere aprobación de contrato, representación y decisión D-04/D-05 |
| Procedimiento de facturación | **IMPLEMENTADO INTERNO** | Comprobante interno no fiscal; factura fiscal/SIFEN pendiente contador |
| Procedimiento de cancelación | **IMPLEMENTADO / PENDIENTE JURÍDICO** | Solicitud programada al fin del período; preaviso/mora pendientes D-06/D-07 |

## 5. Bloqueadores reales del lanzamiento

1. Aprobación legal/fiscal de documentos y decisiones D-04, D-05, D-06, D-07, D-08, D-10, D-11, D-14, D-15, D-16.
2. Validación contable de IVA, RUC, timbrado y SIFEN antes de emitir comprobantes fiscales.
3. Backups: R2 bloqueado por code 10042 y falta autorización para instalar el esquema Linux en el Droplet; respaldo 27/12 ausente.
4. VPN administrativa: definir Tailscale con confirmación o WireGuard; no migrar sin autorización.
5. Copia independiente de la clave `age` y prueba en segundo equipo.
6. Turnstile con token real, prueba de correo externo y revisión operativa de buzones.
7. Autorización expresa para desplegar y crear el primer piloto; no se desplegó ni activó captación.

## 6. Dictamen

- **Técnico:** GO para revisar y fusionar las correcciones/PR pendientes bajo autorización; implementación 022 y respaldo Linux listos para revisión, no desplegados.
- **Comercial:** NO-GO hasta cerrar aprobaciones legales/fiscales, backups externos operativos, VPN y pruebas operativas de correo/Turnstile.


## Candidato propuesto

La siguiente versión propuesta es `v0.1.0-rc.6`, después del tag
`v0.1.0-rc.5`. Incluye evidencia versionada, representación explícita,
cotización y confirmación económica, ciclo de facturación y respaldo Linux.
La imagen local de `81ab1c5` pasó la validación con Compose sintético,
PostgreSQL 18, `nginx -t`, `/up` por HTTPS y arranque del worker y scheduler.
El contenedor arranca como usuario sin privilegios y el árbol de la aplicación
no contiene archivos de claves ni `.env`. No se verificó reproducibilidad
binaria entre compilaciones independientes.

El candidato definitivo sigue pendiente de integrar 022. Hoy la contratación
requiere una aceptación del representante, pero la activación inicial puede
preceder a la conciliación del primer pago. La simulación comercial valida el
ciclo de cotización a cancelación y mantiene abierto ese orden de activación.

En PostgreSQL 18.7 se validaron las migraciones desde cero y desde el esquema
del tag `v0.1.0-rc.5`, con preservación de datos sintéticos y reejecución
sin cambios. Antes de una migración real, verificar el commit de la imagen
desplegada y el esquema de origen, obtener un respaldo cifrado, restaurarlo en
una base aislada y repetir la actualización allí. Validar Compose, Nginx,
`/up`, worker y scheduler antes de habilitar tráfico. Si se requiere recuperar
un esquema anterior tras escrituras nuevas, restaurar una copia verificada en
una base separada y reconciliar las operaciones posteriores al respaldo antes
de conmutar. Las migraciones y restauraciones de producción requieren aprobación.

## Verificaciones de salida pendientes

- [ ] Integrar #17 tras verificar cotización, permiso económico, aceptación jurídica, cierre mensual y complementos anuales.
- [ ] Revisar los nueve borradores con el propietario y el abogado. Validar IVA, RUC, timbrado, SIFEN y vencimientos con el contador.
- [ ] Aprobar el paquete editorial.
- [ ] Verificar prueba externa de Resend y recepción y respuesta en los buzones de soporte autorizados.
- [ ] Probar Turnstile con un token real en un entorno autorizado.
- [ ] Confirmar la decisión de custodia de activos Cloudinary.
- [ ] Autorizar destino privado para backups, verificar subida, restauración y monitoreo independiente.
- [ ] Confirmar acceso administrativo y recuperación.
- [ ] Simular el onboarding de una empresa y un comercio con datos ficticios.

La contingencia manual del **28/12 a las 20:59:41 UTC** produjo un dump
cifrado con manifiesto y `VERIFY_OK`. Se verificaron por separado ambos hashes,
el catálogo de `pg_restore` y la ausencia de un dump en claro en el destino.
La tarea de Windows sigue informando `0xC000013A`. Ese archivo acredita
recuperabilidad de la contingencia manual y deja pendiente la continuidad
automática. La restauración aislada del pipeline Linux se comprobó con datos
sintéticos en PostgreSQL 18.7. Quedan pendientes la instalación del servicio,
la subida externa y la prueba de restauración desde el destino externo.
