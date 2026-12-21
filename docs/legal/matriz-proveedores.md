# Matriz de proveedores y subprocesadores

**Fecha**: 2026-12-17 · **Estado**: borrador para revisión jurídica

Solo se incluyen proveedores identificados en el código o en el despliegue documentado. Cuando la
región o las garantías no están en el repositorio se indica **NO VERIFICADO**; no se presume.

| Proveedor | Entidad prestadora | Finalidad | Categorías de datos | Región efectiva | Países | Rol contractual | Garantías | Documentación |
|---|---|---|---|---|---|---|---|---|
| DigitalOcean | DigitalOcean, LLC | Droplet, aplicación y PostgreSQL | Datos operativos y personales, logs | `nyc1` (Nueva York) según `docs/deployment/production-deployment-report.md` | Estados Unidos | Subencargado de infraestructura | NO VERIFICADO en el repositorio | Contrato del proveedor pendiente de adjuntar |
| Cloudinary | Cloudinary Ltd. (o subsidiaria contratante) | Almacenamiento y entrega de avatares | Imagen de avatar, identificador | EE. UU. por defecto (plan Free sin elección de región); CDN global | Estados Unidos (hosting AWS/GCP); CDN global | Subencargado | DPA público (junio 2026), SCC UE y DPF de Cloudinary Inc.; aplicabilidad a la cuenta **pendiente de verificar** | <https://cloudinary.com/gdpr/dpa> · <https://cloudinary.com/trust/subprocessors> |
| Resend | Resend, Inc. (a confirmar) | Correo transaccional | Correo, nombre, contenido | NO VERIFICADO | NO VERIFICADO | Subencargado | NO VERIFICADO | Pendiente |
| Cloudflare | Cloudflare, Inc. | DNS/CDN/WAF cuando se habilite | IP, metadatos de tráfico, cookies técnicas | Red global; NO VERIFICADO | Múltiples | Proveedor de red / posible subencargado | NO VERIFICADO | `docs/deployment/mvp-release-candidate.md` |
| Neon | Neon, Inc. (a confirmar) | PostgreSQL en otros entornos | Datos de la base | NO VERIFICADO; no configurado aquí | NO VERIFICADO | Subencargado de base de datos | NO VERIFICADO | No identificado en este worktree |
| GitHub / GHCR | GitHub, Inc. | Código y registro de imágenes | Código y artefactos; sin datos de clientes en runtime | NO VERIFICADO | Estados Unidos (a confirmar) | Proveedor de desarrollo | NO VERIFICADO | Flujo de despliegue |
| Namecheap | Namecheap, Inc. | Registro de dominio y DNS | Registros DNS | NO VERIFICADO | NO VERIFICADO | Proveedor de infraestructura | NO VERIFICADO | Informe de despliegue |
| Bunny Fonts | BunnyWay d.o.o. (a confirmar) | Entrega de tipografías | IP y datos técnicos de la solicitud | NO VERIFICADO | NO VERIFICADO | Proveedor de contenido | NO VERIFICADO | Uso en vistas públicas |
| Google Analytics 4 | Google LLC | Analítica opcional con consentimiento | Datos de navegación | NO VERIFICADO | NO VERIFICADO | Subencargado si se habilita | NO VERIFICADO | No habilitado en el entorno disponible |

## Proveedores revisados y no utilizados

- **Cloudflare Turnstile**: no hay integración en el código. No se declara como subprocesador activo.
- **Neon**: no hay configuración en este despliegue. Se revisa solo si otro entorno lo usa.

## Acciones necesarias antes de publicar

1. Obtener el contrato de tratamiento y la región efectiva de cada proveedor que procese datos personales.
2. Documentar el mecanismo de transferencia internacional aplicable.
3. Informar a las empresas contratantes antes de incorporar un subencargado nuevo.
4. Revisar si el proveedor de tipografías recibe datos personales y, si aplica, incluirlo en la política.

## Nota sobre IVA y titularidad

El titular legal declarado es una persona física (Guillermo Peralta) con RUC. La facturación, el IVA
y la forma jurídica de contratación deben validarse con asesoría fiscal antes de emitir documentos
definitivos.

## Clasificación operativa (2026-12-17)

No se considera proveedor activo de producción por el solo hecho de aparecer en el repositorio.

| Proveedor | Clase | Evidencia |
|---|---|---|
| DigitalOcean | **Activo** | Droplet `nyc1` documentado en el despliegue |
| Namecheap | **Activo** | DNS documentado |
| GitHub / GHCR | **Activo** (desarrollo/entrega) | Flujo de imágenes del despliegue |
| Bunny Fonts | **Descontinuado en este worktree** | Tipografías alojadas localmente desde 2026-12-17 |
| Cloudinary | **Previsto / activo según configuración** | Código de avatares; en desarrollo usa almacén en memoria si no hay `CLOUDINARY_URL` |
| Resend | **Previsto** | Clave disponible inválida según el informe de despliegue |
| Cloudflare | **Previsto** | Zona documentada en estado `pending`; DNS aún en Namecheap |
| Google Analytics 4 | **Previsto** | No habilitado; requiere consentimiento |
| Cloudflare Turnstile | **Previsto según otra feature** | No integrado en este worktree; sí en `public-site-commercial` |
| Neon | **No identificado / descontinuado en este entorno** | Sin configuración en este despliegue |

Estado **pendiente de verificación** para todos los proveedores cuya región, entidad prestadora o garantías contractuales no estén documentadas en el repositorio.

## Actualización Cloudinary (2026-12-17, borrador)

- Cloudinary procesa imágenes de avatar en desarrollo (`CLOUDINARY_*_DEV`, raíz `nonify/development`) y producción (`CLOUDINARY_*_PROD`, raíz `nonify/production`), con credenciales separadas y sin credenciales en CI (driver simulado).
- Región efectiva y garantías contractuales continúan **NO VERIFICADO en el repositorio**; no se declaran certificaciones.
- La CSP Report-Only solo permite `https://res.cloudinary.com` en `img-src`.
- Los documentos legales permanecen `approved=false`; este cambio es documentación técnica borrador.

## Actualización Cloudinary (2026-12-21, borrador)

- **DPA público:** <https://cloudinary.com/gdpr/dpa> (PDF junio 2026). Cloudinary
  Ltd. o la subsidiaria contratante actúa como encargado; el cliente como
  responsable o encargado. Incluye SCC de la UE (módulos 2 y 3) y remite a la
  lista de subprocesadores.
- **Subprocesadores:** <https://cloudinary.com/trust/subprocessors>. Incluye AWS y
  Google Cloud (hosting en EE. UU.; UE/APAC solo enterprise), CDN global
  (CloudFront, Akamai, Cloudflare, Fastly) y servicios de soporte/analítica. Aviso
  de 10 días para nuevos subprocesadores con derecho de objeción (DPA §5).
- **Región:** EE. UU. por defecto; el plan Free no permite elegir región.
- **Transferencia internacional:** existe DPF de Cloudinary Inc. y SCC en el DPA.
  La aplicabilidad concreta a la cuenta y al flujo de avatares **no está
  verificada**; no se presume que un DPA público equivalga a aceptación
  contractual.
- **Decisión pendiente:** `docs/commercial-launch/cloudinary-transfer-decision.md`.
  Hasta su aprobación no se habilitan imágenes personales nuevas.
- Este texto no aprueba NONIFY-LEG-006 ni NONIFY-LEG-008.
