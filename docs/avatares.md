# Avatares de entidades (Cloudinary)

Documentación del ciclo de vida de avatares para usuarios, colaboradores, organizaciones y comercios.

## Configuración por entorno

No versionar `.env` ni `.env.prod`. El servicio resuelve y valida la configuración al iniciar:

- `APP_ENV=development|staging|production` (también acepta `local`/`testing` como desarrollo).
- `CLOUDINARY_ROOT_FOLDER`: por defecto `nonify/<entorno>`; si se define, debe coincidir con el entorno (`nonify/development`, `nonify/staging` o `nonify/production`). Un valor de otro entorno impide iniciar la configuración.
- Credenciales: `CLOUDINARY_CLOUD_NAME_DEV|STAGING|PROD`, `CLOUDINARY_API_KEY_*`, `CLOUDINARY_API_SECRET_*` (según el entorno), o las variables sin sufijo `CLOUDINARY_*`, o el formato legado `CLOUDINARY_URL=cloudinary://key:secret@cloud_name`.
- `AVATARS_DRIVER=cloudinary|memory` (por defecto `cloudinary`).
- `CLOUDINARY_FOLDER_MODE=dynamic|fixed` (por defecto `dynamic`; `fixed` envía `asset_folder` en lugar de `folder`).

Reglas de validación:

- En producción `AVATARS_DRIVER=memory` es rechazado y faltar credenciales es error de configuración.
- Si hay variables de Cloudinary pero están incompletas o son inválidas, se devuelve un almacén de error: **nunca se cae silenciosamente a memoria**.
- En desarrollo/pruebas sin ninguna credencial configurada se usa memoria (no persiste entre procesos).
- CI y pruebas usan `AVATARS_DRIVER=memory`; no requieren credenciales reales.
- No se imprimen secretos en logs; el `public_id` no contiene datos personales.

## Estructura de carpetas

```text
nonify/development/users/avatars/<public_id-opaco>
nonify/development/organizations/avatars/<public_id-opaco>
nonify/development/merchants/avatars/<public_id-opaco>
nonify/staging/{users,organizations,merchants}/avatars/<public_id-opaco>
nonify/production/{users,organizations,merchants}/avatars/<public_id-opaco>
```

El `public_id` es aleatorio (32 hex criptográficos) dentro de `{root}/{kind}s/avatars`. No se usa el nombre ni el ID de la entidad en la ruta. En cuentas con carpetas dinámicas se usa `folder` + `public_id`; en cuentas de carpetas fijas usar `CLOUDINARY_FOLDER_MODE=fixed` para enviar `asset_folder`.

## CRUD y reglas

| Entidad | Subida (Create/Update) | Baja (Delete) | Autorización |
|---|---|---|---|
| Usuario/colaborador | `POST /app/profile/avatar` | `DELETE /app/profile/avatar` | Propietario autenticado |
| Organización | `POST /organization/avatar` | `DELETE /organization/avatar` | Administrador con `ManageOrganization` y membresía actual |
| Comercio | `POST /merchant/avatar` | `DELETE /merchant/avatar` | Operador/admin del comercio |
| Superadmin | `POST/DELETE /admin/organizations/{organization}/avatar`, `POST/DELETE /admin/merchants/{merchant}/avatar` | igual | Superadministrador |

- **Validación de imagen**: contenido real detectado (JPEG/PNG/WebP), MIME falsificado rechazado, SVG/ejecutables rechazados, máximo 2 MB, dimensiones máximas 4096×4096 y 16 MP. JPEG/PNG se re-codifican para eliminar EXIF/geolocalización antes de subir; **WebP se decodifica completo y se recodifica a PNG** antes de subir, eliminando de forma efectiva EXIF/XMP/ICC/chunks del contenedor original. La entrega transformada conserva `fl_strip_profile`.
- **Transformaciones**: tres tamaños fijos `sm` 40×40, `md` 96×96, `lg` 256×256 con `f_auto,q_auto`; usuarios usan `c_fill,g_face`; organizaciones y comercios usan `c_fill` sin detección facial. Todas las URLs agregan `fl_strip_profile`.
- **Create/Update**: sube primero; persiste con actualización condicional (`WHERE id = ? AND avatar_public_id = ?`) para detectar reemplazos concurrentes; si falla la persistencia limpia la imagen nueva y conserva la anterior; solo tras confirmar elimina la anterior si pertenece al entorno actual.
- **Delete**: retira la referencia, elimina el recurso solo si el `public_id` empieza con la raíz del entorno actual, solicita invalidación de caché (`Invalidate=true`), audita (`avatar.updated`/`avatar.removed` sin datos personales) y es idempotente. Si falla la eliminación externa se registra una tarea persistente en `avatar_cleanup_tasks` (reintentada por el job `jobs.DeleteAvatarAsset` y la tarea programada cada 5 minutos).
- **Entrega privada**: los avatares nuevos de usuarios y organizaciones se suben como `authenticated` en Cloudinary y se entregan mediante `GET /media/avatars/{kind}/{id}/{size}` (sesión autenticada y correo verificado). La ruta autoriza: usuario propietario o superadmin para usuarios; administrador de la organización, miembro con membresía activa o superadmin para organizaciones. La aplicación obtiene la imagen con URL firmada `authenticated` del lado servidor (nunca expone `public_id`, URL firmada ni credenciales al navegador) y responde con `Cache-Control: private` y `Vary: Cookie`. El recurso original y las derivadas no firmadas no son accesibles públicamente en Cloudinary.
- **Logotipos públicos**: los comercios (`/merchants/avatars/...`) conservan entrega pública `upload`, porque su visibilidad pública está autorizada para el perfil comercial. Las organizaciones nunca se exponen en páginas públicas.
- **Aislamiento**: el store y el servicio rechazan eliminar recursos de otro entorno; las organizaciones nunca se exponen en páginas públicas; las URLs de organizaciones solo se comparten con usuarios autorizados por la aplicación. La eliminación usa el tipo de entrega correspondiente (`authenticated` para usuarios/organizaciones, `upload` para comercios).

## Privacidad y CSP

- Los avatares personales nuevos (usuarios y organizaciones) usan entrega autenticada y autorizada por la aplicación; el `public_id` es opaco y no se envía al frontend. Las imágenes de organizaciones no se publican en páginas públicas.
- **Recursos legados**: referencias `clubmas/...`, URLs absolutas y recursos `nonify/<entorno>/...` creados antes de esta cambio siguen sirviéndose sin moverlos, renombrarlos ni eliminarlos. Para recursos `nonify/<entorno>/...` de la versión anterior que quedaron como `upload` público, la ruta autenticada intenta primero la URL firmada `authenticated` y, solo si Cloudinary responde 404, hace una lectura de compatibilidad por la URL pública existente; no se escribe ni migra nada en producción. La migración de legados continúa siendo un procedimiento separado y autorizado.
- CSP Report-Only mantiene `https://res.cloudinary.com` en `img-src` para logotipos públicos y compatibilidad; los avatares privados se sirven por el mismo origen (`/media/...`). No se pasó a enforce ni se tocó Cloudflare.
- Auditoría: `audit_logs` registra acción, tipo, entidad, `has_image` y fecha; nunca secretos ni nombres.
- **Bloqueadores operativos/legales**: antes de habilitar avatares personales en producción deben confirmarse la región de almacenamiento de Cloudinary, el DPA/garantías contractuales y la retención/eliminación efectiva con el proveedor; también el respaldo externo y la aprobación de privacidad. Esta rama no escribe en Cloudinary producción ni elimina imágenes legadas.

## Huérfanos, reconciliación y compatibilidad

- Reintentos de eliminación: los fallos externos crean una tarea persistente (`avatar_cleanup_tasks`), el job `DeleteAvatarAsset` la reintenta y la tarea programada encola pendientes cada 5 minutos; el borrado es idempotente y usa el tipo de entrega correcto.
- Comando seguro (dry-run): `go run . avatars:reconcile` (también `laravel avatars:reconcile`) informa referencias en el entorno actual, referencias legadas/ajenas preservadas y tareas de limpieza pendientes. No elimina ni modifica recursos.
- Reintentos: job `DeleteAvatarAsset` procesa tareas por `public_id`; la programación encola pendientes cada 5 minutos. La eliminación es idempotente.
- Imágenes legadas (`clubmas/...` o URLs absolutas) siguen sirviéndose; no se mueven, renombran ni eliminan automáticamente. Un reemplazo o baja preserva el recurso legado y solo actualiza la referencia.
- Plan de migración independiente: (1) inventariar `avatar_public_id` legados con lectura; (2) copiar a `nonify/<env>/...` en ventana autorizada con script idempotente; (3) validar URLs; (4) actualizar referencias por lotes verificados; (5) recién después evaluar limpieza del legado con autorización expresa. No ejecutar en producción sin aprobación.

## Costos y consumo

Cada subida genera un recurso original; las transformaciones son derivadas bajo demanda de Cloudinary. Se limitan a tres tamaños y `f_auto,q_auto` para evitar transformaciones innecesarias. La limpieza de reemplazos fallidos y bajas es inmediata o reintentada por cola.

## Pruebas

- Unitarias: resolución de configuración (DEV/PROD/STAGING/URL legada/errores), transformaciones, validación de imágenes.
- Integración: EXIF, aislamiento de borrado, tareas persistentes/reintento, conflicto concurrente, reconciliación dry-run, prueba live opt-in contra Cloudinary Dev (`CLOUDINARY_LIVE_MODE=dev`) y verificación read-only de producción (`CLOUDINARY_LIVE_MODE=prod-config`).
- Feature: CRUD y permisos existentes actualizados.
- E2E Playwright: flujo de UI AvatarField en móvil/escritorio con seed demo y capturas en `docs/reviews/avatars/`.

## Evidencia de verificación (2026-12-17)

- **Cloudinary Dev (real, solo desarrollo)**: prueba controlada con imagen PNG sintética 96×96; se verificó `public_id` con patrón `nonify/development/users/avatars/<32 hex>`, Admin API confirmó `asset_folder=nonify/development/users/avatars`, lectura/transformaciones 40/96/256, reemplazo y eliminación. Al finalizar, la consulta Admin API bajo `nonify/development/` devolvió **0 recursos**; los restos sintéticos de una ejecución fallida previa también se eliminaron (2 recursos) y la verificación posterior quedó en 0.
- **UI real (Chromium móvil 390 y escritorio 1440)** con Cloudinary Dev: creación, visualización de imagen transformada, reemplazo y eliminación con confirmación; capturas en `docs/reviews/avatars/{empty,created,replaced,confirm,deleted}-{mobile,desktop}.png`.
- **Prueba UI con almacén simulado** (`avatar-ui.spec.ts`): creación/eliminación con confirmación, estados accesibles y capturas de AvatarField; WebKit móvil valida la sección en CI.
- **Producción**: `TestLiveCloudinaryProductionConfigOnly` valida en memoria `APP_ENV=production`, `CLOUDINARY_*_PROD` completos y raíz `nonify/production`, sin crear cliente ni realizar peticiones. Se ejecutó `docker compose -f compose.production.yml config --format json` con Docker Desktop CLI y `.env.prod` como `env_file` (variables de despliegue ficticias): salida 0; `app`, `worker` y `scheduler` reciben `APP_ENV=production` y las tres variables `CLOUDINARY_*_PROD` (verificadas solo como presencia, sin imprimir valores), sin variables `_DEV`. El daemon no estaba iniciado, por lo que no se levantaron contenedores ni se realizaron operaciones reales en producción.
- **Fallos y concurrencia**: pruebas de subida/borrado fallido, limpieza de imagen nueva si falla persistencia, conflicto de actualización concurrente (`ErrConflict`), tarea persistente de reintento y reintento idempotente, reconciliación dry-run, preservación de imágenes legadas y rechazo de eliminación de otro entorno.
- **Privacidad/tenant**: pruebas de permisos existentes de usuario, organización, comercio y superadmin; organizaciones nunca expuestas en páginas públicas; auditoría sin secretos; EXIF eliminado de JPEG/PNG y WebP con `fl_strip_profile`.

### Ajustes de revisión independiente (2026-12-17)

- Staging y producción prohíben `AVATARS_DRIVER=memory`; solo desarrollo/pruebas sin credenciales usan memoria. En error de configuración la raíz lógica se deriva del `APP_ENV` para no confundir recursos de producción.
- Store y memoria rechazan `..` en `public_id`; si falla `crypto/rand` la subida falla en lugar de usar un identificador predecible.
- Se revalida el límite de 2 MB tras re-codificar JPEG/PNG y se decodifica WebP completo antes de aceptarlo. Si falta `CloudName` no se generan URLs malformadas.
- Reintentos: una tarea de otro entorno se descarta solo en la base local, sin tocar el recurso remoto.
- UI con clases `cm-btn` del design system, operación completa por teclado y prueba interactiva en Chromium móvil/escritorio y WebKit móvil (organización).
