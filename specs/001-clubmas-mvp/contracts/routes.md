# Contrato de rutas: Club Más MVP

**Fecha**: 2026-12-06

Todas las rutas pertenecen al grupo `web` (sesión y CSRF). Las privadas usan
`auth.Authenticate`; además, cada controlador autoriza con policies según el contexto
(institución o comercio). Los identificadores de institución o comercio que vienen en la URL o en
el formulario se validan siempre contra los roles del usuario en el servidor.

Las páginas Inertia se indican con el componente Vue en `resources/js/pages`. Los formularios se
envían como peticiones HTTP normales; un error de validación redirige de vuelta con los errores.

## Públicas (vistas de servidor)

| Método | Ruta | Nombre | Respuesta |
| --- | --- | --- | --- |
| GET | `/` | `home` | Landing |
| GET | `/comercios/{merchantSlug}` | `public.merchants.show` | Comercio y beneficios publicados |
| GET | `/beneficios/{benefitSlug}` | `public.benefits.show` | Detalle de beneficio publicado |
| GET | `/sitemap.xml` | — | Mapa del sitio |
| GET | `/robots.txt` | — | Reglas de indexación; paneles con `Disallow` |
| POST | `/solicitar-demo` | `leads.store` | Crea `commercial_leads`; redirige con mensaje |
| GET | `/ingresar` | `login` | Formulario de acceso |
| GET | `/registro/{token}` | `register.invitation` | Registro mediante invitación |
| GET | `/acceso/{enrollmentToken}` | `enrollment.create` | Solicitud de acceso por enlace de empresa |
| GET | `/verificar-correo/{id}/{hash}` | `verification.verify` | Verificación de correo |

## Autenticación (invitados)

| Método | Ruta | Nombre |
| --- | --- | --- |
| POST | `/ingresar` | — |
| POST | `/salir` | — |
| GET / POST | `/recuperar-contrasena` | `password.request` |
| GET / POST | `/restablecer-contrasena/{token}` | `password.reset` |
| GET | `/verificar-correo` | `verification.notice` |
| POST | `/reenviar-verificacion` | `verification.send` |
| POST | `/registro` | `register.store` |
| POST | `/acceso` | `enrollment.store` |

Límite: 5 intentos fallidos por minuto y combinación correo + IP en acceso y recuperación.

## Portal del beneficiario (`/app`, requiere correo verificado y membresía)

| Método | Ruta | Componente |
| --- | --- | --- |
| GET | `/app` | `Beneficiary/Home` |
| GET | `/app/beneficios` | `Beneficiary/Benefits/Index` (filtros `q`, `categoria`, `comercio`, `ciudad`, `tipo`, `disponibilidad`) |
| GET | `/app/beneficios/{benefit}` | `Beneficiary/Benefits/Show` |
| GET | `/app/comercios/{merchant}` | `Beneficiary/Merchants/Show` |
| POST | `/app/beneficios/{benefit}/obtener` | Genera cupón; redirige al cupón |
| GET | `/app/cupones` | `Beneficiary/Coupons/Index` (pestaña `estado`) |
| GET | `/app/cupones/{coupon}` | `Beneficiary/Coupons/Show` |
| GET | `/app/cupones/{coupon}/qr` | PNG del QR |
| POST | `/app/cupones/{coupon}/cancelar` | Pasa a `cancelled` |
| GET | `/app/favoritos` | `Beneficiary/Favorites` |
| POST / DELETE | `/app/favoritos/{benefit}` | Añade o quita |
| GET | `/app/perfil` | `Beneficiary/Profile` |
| PUT | `/app/perfil` | Actualiza perfil |
| PUT | `/app/perfil/contrasena` | Cambia contraseña |
| POST | `/app/sesiones/{id}/cerrar` | Cierra otra sesión |

## Portal empresarial (`/empresa`, rol `org_admin` en la institución)

| Método | Ruta | Componente / acción |
| --- | --- | --- |
| GET | `/empresa` | `Organization/Dashboard` |
| GET | `/empresa/beneficiarios` | `Organization/Members/Index` (búsqueda y filtro por estado) |
| POST | `/empresa/beneficiarios/invitar` | Crea `invitations` y envía correo |
| POST | `/empresa/beneficiarios/importar` | Vista previa de CSV/Excel |
| POST | `/empresa/beneficiarios/importar/{preview}/confirmar` | Confirma la importación |
| POST | `/empresa/beneficiarios/importar/{preview}/cancelar` | Descarta la vista previa |
| POST | `/empresa/solicitudes/{request}/aprobar`, `/rechazar` | Resuelve solicitudes |
| POST | `/empresa/membresias/{membership}/estado` | `activar`, `suspender`, `desactivar` |
| POST | `/empresa/enlace/regenerar` | Nuevo token de afiliación |
| GET | `/empresa/beneficiarios/exportar` | Exportación CSV |
| GET | `/empresa/suscripcion` | `Organization/Subscription` |
| GET | `/empresa/informes` | `Organization/Reports` (filtro `desde`, `hasta`) |

## Portal de comercios (`/comercio`, roles `merchant_admin` o `merchant_operator`)

| Método | Ruta | Componente / acción | Rol |
| --- | --- | --- | --- |
| GET | `/comercio` | `Merchant/Dashboard` | admin |
| GET / PUT | `/comercio/perfil` | `Merchant/Profile` | admin |
| POST / PUT / DELETE | `/comercio/sucursales[/{branch}]` | Sucursales | admin |
| POST / DELETE | `/comercio/operadores` | Operadores | admin |
| GET | `/comercio/beneficios` | `Merchant/Benefits/Index` | admin |
| GET / POST | `/comercio/beneficios/crear` | `Merchant/Benefits/Create` | admin |
| GET / PUT | `/comercio/beneficios/{benefit}/editar` | `Merchant/Benefits/Edit` | admin |
| POST | `/comercio/beneficios/{benefit}/enviar` | Pasa a `pending_approval` | admin |
| POST | `/comercio/beneficios/{benefit}/suspender`, `/reactivar` | Cambia estado | admin |
| GET | `/comercio/cupones` | `Merchant/Coupons/Scan` | admin, operator |
| POST | `/comercio/cupones/validar` | Consulta por `code`; devuelve validez | admin, operator |
| POST | `/comercio/cupones/canjear` | Confirma el canje | admin, operator |

## Administración general (`/admin`, `is_superadmin`)

| Método | Ruta | Área |
| --- | --- | --- |
| GET | `/admin` | Indicadores |
| GET / POST / PUT | `/admin/organizaciones[/{organization}]` | Empresas e instituciones |
| POST | `/admin/organizaciones/{organization}/habilitar` | Inicia la prueba |
| GET / POST / PUT | `/admin/comercios[/{merchant}]`, `/sucursales` | Comercios |
| POST | `/admin/comercios/{merchant}/usuarios` | Asigna administradores y operadores |
| POST | `/admin/comercios/{merchant}/usuarios` | Asigna administradores y operadores |
| GET / PUT | `/admin/beneficios/{benefit}/aprobar`, `/rechazar`, `/suspender`, `/reactivar` | Aprobación, rechazo, suspensión y publicación |
| GET / PUT | `/admin/beneficios/{benefit}/aprobar`, `/rechazar` | Aprobación y publicación |
| GET / PUT | `/admin/suscripciones/{subscription}` | Estado y aceptación comercial |
| GET / POST | `/admin/tarifas` | `pricing_plans` |
| GET | `/admin/facturacion` | Registros de facturación y vencimientos |
| POST | `/admin/facturacion/{record}/pagos` | Registra un pago manual |
| GET / POST | `/admin/solicitudes/{lead}/aprobar`, `/rechazar` | Solicitudes comerciales |
| GET / POST / PUT | `/admin/categorias[/{category}]` | Categorías |
| GET / PUT | `/admin/usuarios/{user}/roles` | Roles y permisos |
| GET / PUT | `/admin/contenido` | Ajustes del sitio público |
| GET | `/admin/auditoria` | Registro de auditoría |
| GET | `/admin/cupones`, `/admin/canjes` | Consulta global |

## Respuestas de error

| Situación | Respuesta |
| --- | --- |
| Invitado en ruta privada | Redirección a `login` (se guarda la URL destino) |
| Sin permiso en el contexto | 403 con mensaje en español |
| Registro de otra institución o comercio | 404 (`auth.DenyAsNotFound`) |
| Validación fallida | Redirección con errores por campo (422 para JSON) |
| Canje rechazado | 422 con `reason` (`used`, `expired`, `cancelled`, `wrong_merchant`, `wrong_branch`, `membership_inactive`, `benefit_unavailable`, `merchant_inactive`) |
| Cupón no encontrado | 404 con `reason: not_found` |
