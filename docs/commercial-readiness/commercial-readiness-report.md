# Commercial Readiness Report — Nonify v0.1.0-rc.6 (preparación)

**Feature:** `020-commercial-readiness` · **Base:** main `c8a0047` (rc.5 desplegado)
**Estado:** preparación, sin despliegue. `approved=false` en toda la documentación legal.

## 1. Cierre de riesgos operativos residuales

| Pendiente | Estado |
|---|---|
| `pre-rc5.dump` en el servidor | **Resuelto**: cifrado con `age` (destino: equipo del operador), manifiesto con hashes, round-trip verificado y archivo válido (`pg_restore --list`: 311 entradas, `nonify_prod`). Texto claro eliminado en servidor y local. Permisos 600. |
| DNS en WSL sin Tailscale | **Verificado**: con `tailscale down`, `example.com` y `nonify.app` resuelven al instante (fallback `1.1.1.1`); al reconectar, MagicDNS vuelve. `resolv.conf` fijado con `100.100.100.100` + `1.1.1.1` y `generateResolvConf=false` para persistencia. |
| Política Tailscale | Preparada y lista para aplicar (`docs/deployment/tailscale-policy.hujson`); script de validación posterior en `scripts/ops/verify-tailscale-access.sh`. **No aplicada** (sin API): requiere consola. |
| SSH de recuperación | **Verificado operativo**: alias `nonify-prod-recovery` (IP pública restringida) y `nonify-prod` (MagicDNS) autenticados después del reinicio. |
| Licenciamiento Tailscale | **Confirmado**: Personal = uso no comercial (FAQ oficial). Uso comercial corresponde a Standard (USD 8/usuario/mes). No se contrató. Consulta a soporte preparada en la sección 4. |
| Copia de la clave `age` | Instrucciones en la sección 8. **Pendiente**: no existe destino externo autorizado; no se copió a ningún servicio. |

## 2. Estado legal

Nueve documentos en `resources/content/legal/` (`privacidad`, `terminos`,
`cookies`, `contrato-suscripcion`, `acuerdo-comercios`, `dpa`, `uso-aceptable`,
`subprocesadores`, `conservacion`), todos con `approved=false`. Paquete de
revisión completo en `docs/legal/` (inventario de tratamientos, revisión de
consistencia, hallazgos, matrices de proveedores, condiciones comerciales y
decisiones pendientes).

Verificación de vigencia (2026-12-19, fuentes oficiales):

- **Ley 7593/2025** de Protección de Datos Personales: publicada el
  2025-11-27; **entra en vigor el 2027-11-27** (art. 57, vacatio de 24 meses).
  Reglamentación pendiente dentro del mismo plazo (art. 60). El MITIC
  confirmó la vigencia a finales de 2027 y la creación prevista de la Agencia
  Nacional de Protección de Datos Personales. Puntos que la ley delega a la
  reglamentación: casos de oficial de protección (art. 18), representante de
  no establecidos (art. 12) y contenido de la evaluación de impacto.
  Obligaciones anticipables: base legal del tratamiento (art. 5),
  consentimiento probatorio (art. 6), derechos de acceso/rectificación/
  oposición/supresión/portabilidad (arts. 26–31), transferencias
  internacionales con nivel adecuado o garantías (art. 19), notificación de
  brechas en 72 h (art. 17), multas de 20 a 2.500 jornales (hasta 10.000 en
  datos sensibles de niños/as).
- **Ley 4868/2013** de Comercio Electrónico: vigente (información del
  proveedor art. 7, retracto, factura electrónica).
- **Ley 1334/1998** de Defensa del Consumidor: vigente (información art. 15,
  retracto 7 días art. 26, cláusulas abusivas art. 28).
- Tributario (IVA, RUC, facturación electrónica SIFEN): requiere confirmación
  del contador.

### Decisiones pendientes agrupadas

- **Propietario** (matriz `docs/legal/matriz-decisiones-pendientes.md` #1–#18):
  fecha de corte, altas/bajas, ajustes anuales, medios/plazos de pago,
  facturación y vencimientos, mora, preaviso de cancelación, cambios de
  precio, disponibilidad/soporte, exportación al terminar, conservación,
  puntos/cupones al finalizar, reclamos de comercios, responsabilidad
  contractual, transferencias internacionales, gestión de incidentes,
  aceptación de términos por versión y oficial de protección.
- **Abogado**: vigencia y articulación Ley 7593/2025 vs. 6534/2020, cláusulas
  de transferencia internacional (art. 19) para Neon/Cloudflare/Cloudinary/
  Resend/Turnstile, textos de consentimiento informado, DPA con empresas y
  comercios, política de brechas 72 h.
- **Contador**: emisión de comprobantes (SIFEN), tratamiento del IVA sobre
  Gs. 150.000/10.000, facturación del período de prueba (sin cargo) y de la
  baja/mora.

Ningún documento se aprobó ni publicó en esta tarea.

## 3. Cloudinary

| Tema | Estado verificado |
|---|---|
| DPA | **Existe DPA público** (versión junio 2026): Cloudinary es procesador; garantiza compromisos de confidencialidad, seguridad y subprocesadores con acuerdos equivalentes. |
| Subprocesadores | Lista pública: AWS y Google Cloud (hosting, EE. UU.); CDN global (CloudFront, Akamai, Cloudflare, Fastly); aviso de nuevos subprocesadores con 10 días para objetar. |
| Región | Por defecto **EE. UU.**; entornos EU/APAC para clientes Enterprise. En el plan Free no se elige región. |
| Transferencias | Mecanismos SCC de la UE y certificación EU-U.S. Data Privacy Framework (Cloudinary Inc.). |
| Retención / eliminación | El borrado es inmediato y permanente con `invalidate: true`; sin invalidación, copias en CDN pueden persistir hasta 30 días. Las versiones de backup persisten hasta borrarse expresamente (en Free cuentan contra créditos). |
| Entrega autenticada | Documentada: tipo `authenticated` con URL firmada/token de corta duración. La implementación ya la usa en rutas autorizadas con `Cache-Control: private`. |
| Límites Free | Cuenta real: 25 créditos/mes (1 crédito = 1.000 transformaciones, 1 GB de almacenamiento o 1 GB de ancho de banda de imágenes). Uso a la fecha: ~0,22 créditos. |

Conclusión: garantías contractuales públicas suficientes para preparar la
revisión legal; **no se habilitaron nuevos tratamientos de imágenes
personales** y no se modificó ningún recurso (la cuenta solo contiene samples).

## 4. Licenciamiento Tailscale (consulta preparada, no enviada)

> We operate a single-operator commercial production server and currently use a
> Gmail-based tailnet on the Personal plan solely for SSH administration of
> that server. Does this internal administrative use qualify under Personal,
> or is Standard required? If Standard is required, is there a single-seat
> option?

Alternativas si Personal no es elegible: Standard (USD 8/usuario/mes; excede
el tope aprobado), Headscale autogestionado (descartado por costo operativo
en esta fase) o retorno a WireGuard manual (configuraciones conservadas).

## 5. Correo corporativo

- **Envío**: dominio `nonify.app` verificado en Resend (sa-east-1), SPF/DKIM
  activos, DMARC `p=none`.
- **Recepción real**: MX `receive-sae1.forge.rmta.net` verificado. La API de
  recepción de Resend **lista los mensajes recibidos** en `hola@nonify.app` y
  `beneficios@nonify.app` (verificado con los mensajes de prueba, IDs
  `e91bd950-…` y `bc5b54a7-…`). El operador puede leerlos por dashboard o API:
  `delivered` ya no es la única evidencia.
- **Automatización**: no existe webhook `email.received` ni endpoint en la app.
  Para procesar en la plataforma haría falta: endpoint HTTPS con verificación
  de firma (secreto `whsec_…`), guardado del mensaje y, si se desea, reenvío
  a un buzón humano. Responder a remitentes externos se puede hacer enviando
  un correo nuevo desde `notificaciones@` (no se probó con un remitente
  externo real; queda una prueba controlada con el correo del propietario).
- No se contrataron proveedores ni se envió prospección.

## 6. Turnstile

- Widget “Nonify Public Forms” para `nonify.app`; secreto válido (token
  inválido → `invalid-input-response`).
- En navegador automatizado: el script y la plataforma de challenge cargan,
  pero **no se emite token** (sin iframe interactivo ni checkbox expuesto).
  Se reintentó con render manual y espera de 60 s.
- Pendiente (única intervención): completar el challenge en un navegador real
  del propietario y verificar token válido server-side, reutilización,
  expiración, hostname, accesibilidad y móvil. No se generaron prospectos.

## 7. Páginas públicas y SEO/GEO

Estado real en producción (2026-12-19):

| URL | HTTP | Indexable | Gate |
|---|---|---|---|
| `/` | 200 | Sí (sitemap) | — |
| `/preguntas-frecuentes` | 200 | Sí (sitemap) | — |
| `/precios` | 200 | No (`noindex`) | Excepción editorial; metadatos sin aprobar |
| `/empresas`, `/comercios`, `/colaboradores` | 404 | No | `published_pages` debe incluir `commercial` |
| `/recursos` | 404 | No | `published_pages` + artículos `approved` |
| `/privacidad`, `/terminos` | 404 | No | Legales `approved=false` |
| `/contacto` | 200 | No (noindex) | Operativa; ver captación |

- Sitemap real: solo `/` y `/preguntas-frecuentes`. Canonical y schema
  verificados en la auditoría SEO previa (Lighthouse móvil 97/100/93/100).
- Listas para publicar tras aprobación: `/empresas`, `/comercios`,
  `/colaboradores` (contenido y metadata ya aprobados en código, gate
  `commercial`), `/precios` (requiere aprobación editorial de metadata),
  `/recursos` (requiere aprobación de artículos).
- Search Console: dominio verificable con el TXT `google-site-verification`
  ya presente en DNS; enviar `https://nonify.app/sitemap.xml`. Bing
  Webmaster Tools: alta manual del mismo sitemap (IndexNow no configurado).
- GA4 desactivado (sin etiquetas en el HTML).

## 8. Copia independiente de la clave `age` (instrucciones)

1. Crear un pendrive USB cifrado (LUKS/VeraCrypt) o un gestor de contraseñas
   con entrada segura, de uso exclusivo para recuperación.
2. Copiar `~/.config/nonify/age.key` (0600) a ese medio, fuera del Droplet y
   del repositorio. Nunca por correo ni servicios en la nube sin cifrar.
3. Probar el descifrado desde el medio en otra máquina y registrar quién,
   dónde y cuándo (sin registrar el contenido).
4. Guardar el medio en un lugar físico seguro, separado del equipo operador.
5. Rotar la clave solo con un plan de re-cifrado de backups existentes.

**Estado: pendiente de destino autorizado por el propietario.**

## 9. Precios y facturación

Fuente única en código (`services/billing/terms.go`), verificada contra
landing, calculadora (consume términos del servidor), panel de suscripciones
y textos legales:

| Condición | Definida | Código |
|---|---|---|
| Mínimo mensual | Gs. 150.000 + IVA | `InitialMinimumFee = 150000` |
| Colaboradores incluidos | 15 | `InitialIncludedMembers = 15` |
| Adicional | Gs. 10.000 + IVA | `InitialPricePerMember = 10000` |
| Prueba gratuita | 30 días, sin conversión automática | `DefaultTrialDays = 30`; activación manual |
| Pago anual anticipado | 10% | `InitialAnnualDiscountPercent = 10` (validación exige ≥10) |
| Protección de tarifa | — | 12 meses mínimo (validación 12–60) |
| Comercios / comisión | Gratuitos, sin comisión por canje | Sin lógica de comisión en canjes; el descuento lo financia el comercio |

Sin discrepancias de importes. Las decisiones comerciales pendientes
(corte, prorrateos, mora, cancelación) son contractuales (sección 2) y no
requieren cambios de cálculo para los casos definidos.

## 10. Validación funcional integral

Ejecutada en PostgreSQL 18.7 desechable (vía túnel al Droplet, entorno
eliminado al finalizar), sin datos productivos:

- Suite objetivo **verde** (`tests/feature`, 581 s): billing/pilot
  billing/subscriptions/payments, leads/commercial, coupons
  (issue/limits/redemption), memberships/invitations, beneficiary access,
  merchants/admin, auth.
- Aislamiento multiempresa verificado por suites existentes:
  `TestOrganizationReportsFilterByPeriodAndIsolateData` y
  `TestImportPreviewIsIsolatedByOrganization` (incluidas en la corrida).
- La suite completa se revalida con los required checks del PR.

## 11. Captación comercial

Flujo existente (`handlers/public/leads.go`): persistencia del lead **antes**
de encolar correos, deduplicación de 10 minutos, honeypot, consentimiento de
marketing separado, Turnstile server-side cuando ambas claves existen, cola
tolerante a fallos y estados administrados en `/admin/leads`.

Estado: el formulario de la home y `/contacto` responden hoy; las páginas
comerciales permanecen 404 por gates. **Recomendación: no usar estos canales
con prospectos reales** hasta aprobar la política de privacidad y confirmar
la lectura operativa del correo (sección 5). No se enviaron correos
comerciales.

## 12. Onboarding

Procedimiento documentado en `docs/commercial-readiness/onboarding.md`
(primera empresa, primer comercio, primer grupo de colaboradores, soporte,
facturación, baja). No se crearon clientes reales.

## 13. Hallazgos y correcciones implementadas

- `pre-rc5.dump` en texto claro en el servidor → cifrado y eliminado (sección 1).
- DNS de WSL frágil tras reinicios → `resolv.conf` fijado y verificado con y sin Tailscale.
- Vigencia de la Ley 7593/2025 aclarada en `docs/legal/referencias-juridicas.md`.
- Sin hallazgos críticos de código en precios, aislamiento ni captación.

## 14. Bloqueadores reales

1. Aprobación legal (abogado) y decisiones del propietario/contador.
2. Aplicación manual de la política ACL de Tailscale y decisión de
   licenciamiento (consulta preparada; Standard excede el presupuesto).
3. Copia independiente de la clave `age` en destino autorizado.
4. Interacción humana para Turnstile con token real.
5. Prueba de recepción desde un remitente externo real.
6. Autorización para desplegar rc.6 (no solicitada en esta fase).

## 15. Dictamen

- **Técnico: GO** para mantener la operación y preparar el lanzamiento;
  la plataforma rc.5 está estable, con backups, GHCR y despliegue confiable.
- **Comercial: NO-GO todavía.** Faltan las aprobaciones legales, la política
  ACL, la definición de licenciamiento, la copia de la clave de recuperación
  y la validación interactiva de Turnstile. El código y los contenidos
  comerciales están consistentes y listos para activarse por configuración
  cuando se aprueben.
