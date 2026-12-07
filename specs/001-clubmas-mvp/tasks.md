---
description: "Task list for implementation of Club Más MVP"
---

# Tasks: Club Más MVP

**Input**: Design documents from `specs/001-clubmas-mvp/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Se incluyen porque la constitución (principio IX) y `AGENTS.md` exigen pruebas automatizadas de autenticación, autorización, aislamiento, cupones, concurrencia, suscripción y facturación. Se escriben antes que la implementación de cada historia.

**Organization**: Las tareas se agrupan por historia de usuario (numeración de `spec.md`) para que cada una se implemente y pruebe de forma independiente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Puede ejecutarse en paralelo (archivos distintos, sin dependencias de tareas incompletas)
- **[Story]**: Historia de usuario a la que pertenece la tarea (US1…US11)
- Cada tarea indica la ruta exacta del archivo

## Path Conventions

Proyecto único generado con `laravel new` (módulo Go `app`), según `plan.md`: `handlers/`, `services/`, `policies/`, `models/`, `database/`, `mails/`, `jobs/`, `commands/`, `resources/js/`, `resources/views/`, `tests/{unit,integration,feature}/`, `docker/`.

## Flujo de trabajo (obligatorio)

- Cada fase se implementa en su propia rama y Git Worktree dentro de `.worktrees/`, con el nombre indicado en el encabezado de la fase. Nunca se desarrolla sobre `main`.
- Cada historia tiene su propia funcionalidad de Spec Kit (`specs/002-…` a `specs/012-…`) con su `spec.md`, `plan.md` y `tasks.md`; las tareas de este documento son la lista agregada del producto y las tareas por historia se copian en cada `tasks.md`.
- Antes de la Fase 3 deben pasar las pruebas técnicas 1 y 2 de `research.md`; antes de la Fase 8, las pruebas 3 a 5; antes de la Fase 8 (operador con cámara), la prueba 6.
- El proxy inverso es Nginx, como indican la constitución y `AGENTS.md`.

## Fase 1: Configuración (infraestructura compartida)

**Propósito**: Crear el proyecto y su base operativa

- [ ] T000 Crear el commit base en `main` (constitución, configuración de Spec Kit y `AGENTS.md`), con autorización expresa; es requisito del principio X para crear ramas desde una versión actualizada de `main`
- [ ] T001 Crear el proyecto con `laravel new` en el worktree `.worktrees/001-scaffold`, comprobar Go 1.27 o superior y fijar la versión de Laravel Go en `go.mod` (prueba técnica 1 de `research.md`)
- [ ] T002 Crear `.gitignore` con `.worktrees/`, `.env`, `storage/` temporal y artefactos de compilación en la raíz del repositorio
- [ ] T003 [P] Crear `.dockerignore` que excluya `.worktrees/`, `node_modules/` y `.env` en la raíz del repositorio
- [ ] T004 [P] Crear `docker/compose.yml` con PostgreSQL en red interna, sin puerto publicado, y el servicio de la aplicación
- [ ] T005 [P] Crear `docker/Dockerfile` multietapa (compilación del frontend, compilación de Go, imagen final sin privilegios) y `docker/nginx.conf` con terminación HTTPS y proxy inverso
- [ ] T006 Crear `.env.example` sin credenciales reales: `APP_TIMEZONE=America/Asuncion`, `MAIL_MAILER=log`, sesión en base de datos, disco `public`
- [ ] T007 Sustituir el andamiaje React por Vue 3 con TypeScript estricto usando el adaptador de Inertia para Vue en `resources/js/app.ts` y `resources/views/app.html` (prueba técnica 2 de `research.md`)
- [ ] T008 Instalar y configurar Tailwind CSS y shadcn-vue en `resources/js/components/ui/` con el tema verde, blanco y neutros del mockup
- [ ] T009 Configurar la zona horaria `America/Asuncion`, el idioma español y el formato de guaraníes en `bootstrap/app.go` y `resources/js/lib/format.ts`
- [ ] T010 Crear los comandos de verificación en `package.json` (`check`, `build`) y documentar `gofmt`, `go vet`, `go build`, `go test` en `AGENTS.md`

---

## Fase 2: Base (requisitos previos comunes)

**Propósito**: Estructura compartida sin la cual ninguna historia puede implementarse

**CRÍTICO**: Ninguna historia de usuario puede comenzar hasta completar esta fase

- [ ] T011 Crear la migración y el modelo de roles en `database/migrations/` y `models/role.go`, `models/permission.go`, `models/role_permission.go`, `models/user_role.go` según data-model.md: `roles.name`, `permissions.name`, `user_roles.user_id`, `user_roles.role_id`, `user_roles.organization_id`, `user_roles.merchant_id`
- [ ] T012 Crear el seeder de roles y permisos (`superadmin`, `org_admin`, `merchant_admin`, `merchant_operator`, `beneficiary`) en `database/seeders/roles_seeder.go`
- [ ] T013 [P] Implementar el contexto de institución y comercio en `services/tenancy/context.go`: resuelve los roles del usuario y exige coincidencia con el identificador recibido
- [ ] T014 [P] Implementar policies base en `policies/user.go` (`IsSuperadmin`, `HasRole`) con el patrón de envoltura para superadministradores
- [ ] T015 [P] Implementar el registro de auditoría en `services/tenancy/audit.go` y su migración y modelo en `models/audit_log.go` según data-model.md: `audit_logs.action`, `audit_logs.organization_id`, `audit_logs.merchant_id`, `audit_logs.details`, `audit_logs.auditable_type`, `audit_logs.auditable_id`
- [ ] T016 Implementar la página de error `resources/js/pages/Error.vue` y las vistas de error 403 y 404 en `resources/views/errors/` en español
- [ ] T017 [P] Crear los componentes compartidos de estado vacío, carga, error y éxito en `resources/js/components/Status.vue`
- [ ] T018 [P] Crear las pruebas de policies en `tests/unit/policies_test.go`: superadministrador permitido, usuario sin rol denegado
- [ ] T019 [P] Crear la prueba de auditoría en `tests/integration/audit_test.go`: una operación auditada escribe una fila y se deshace con la transacción

- [ ] T163 [P] Crear migración y modelo del registro de notificaciones en `models/notification.go` según data-model.md: `notifications.user_id`, `notifications.recipient_email`, `notifications.kind`, `notifications.sent_at`
- [ ] T164 Implementar el registro de cada correo transaccional enviado en `services/notifications/log.go` y usarlo en todos los mailables de `mails/` (FR-064)

**Punto de control**: Base lista; las historias pueden comenzar

---

## Fase 3: Historia 8 - Autenticación y cuentas (Priority: P1)

**Rama y worktree**: `002-autenticacion` · **Funcionalidad**: `specs/002-autenticacion/`

**Objetivo**: Acceso seguro por invitación, verificación de correo, recuperación de contraseña, sesiones y perfil

**Prueba independiente**: Un usuario invitado se registra, verifica su correo, inicia y cierra sesión, recupera su contraseña y actualiza su perfil; el acceso libre está bloqueado

### Tests for User Story 8

- [ ] T020 [P] [US8] Prueba de acceso y cierre de sesión en `tests/feature/auth_test.go`: credenciales válidas entran, inválidas no, invitados son redirigidos a `login`
- [ ] T021 [P] [US8] Prueba de límite de intentos en `tests/feature/auth_throttle_test.go`: al sexto fallo en un minuto se rechaza el intento
- [ ] T022 [P] [US8] Prueba de registro solo por invitación en `tests/feature/registration_test.go`: sin token válido no se crea cuenta
- [ ] T023 [P] [US8] Prueba de verificación y recuperación de correo en `tests/feature/verification_test.go`
- [ ] T024 [P] [US8] Prueba de sesiones y perfil en `tests/feature/profile_test.go`

### Implementation for User Story 8

- [ ] T025 [US8] Añadir `is_superadmin` a `users` en una migración nueva y en `models/user.go` según data-model.md: `users.is_superadmin`, `users.email_verified_at`, `users.remember_token`
- [ ] T026 [US8] Configurar `auth.Session[models.User]`, `inertia.Middleware` con datos compartidos y cookies seguras en `bootstrap/app.go`
- [ ] T027 [US8] Implementar acceso, cierre de sesión y límite de intentos en `handlers/auth/sessions.go` y las rutas `login` en `routes/web.go`
- [ ] T028 [US8] Implementar registro por invitación en `handlers/auth/registrations.go` con validación de correo, nombre y contraseña
- [ ] T029 [US8] Implementar las rutas `verification.notice`, `verification.verify`, `password.request` y `password.reset` en `handlers/auth/verification.go` y `handlers/auth/password_reset.go`
- [ ] T030 [US8] Implementar actualización de perfil y cambio de contraseña en `handlers/auth/profile.go` según data-model.md: `users.name`, `users.email`, `users.password`
- [ ] T031 [US8] Implementar consulta y cierre de otras sesiones en `handlers/auth/sessions_manage.go` usando las sesiones del driver de base de datos
- [ ] T032 [P] [US8] Crear las páginas `Auth/Login.vue`, `Auth/ForgotPassword.vue`, `Auth/ResetPassword.vue`, `Auth/Register.vue` y `Auth/VerifyEmail.vue` en `resources/js/pages/`
- [ ] T033 [P] [US8] Crear la página `Beneficiary/Profile.vue` con los tipos de props en `resources/js/types/profile.ts`
- [ ] T034 [P] [US8] Crear los mailables de verificación y recuperación en `mails/` con vistas en `resources/views/mails/`
- [ ] T035 [US8] Crear factories de usuario en `database/factories/user_factory.go`

**Punto de control**: La historia 8 funciona de forma independiente

---

## Fase 4: Historia 5 - Gestionar comercios y beneficios (Priority: P1)

**Rama y worktree**: `003-comercios-beneficios` · **Funcionalidad**: `specs/003-comercios-beneficios/`

**Objetivo**: El superadministrador incorpora comercios, sucursales, administradores y operadores, y publica beneficios

**Prueba independiente**: Se crea un comercio con una sucursal y un operador, se publica un beneficio y un administrador sin permiso recibe 403

### Tests for User Story 5

- [ ] T036 [P] [US5] Prueba de creación y asignación en `tests/feature/admin_merchants_test.go`
- [ ] T037 [P] [US5] Prueba de aprobación de beneficios en `tests/feature/admin_benefits_test.go`: un beneficio sin aprobar no aparece como publicado
- [ ] T038 [P] [US5] Prueba de estados del beneficio en `tests/unit/benefit_status_test.go`: transiciones de `data-model.md` sección 3

### Implementation for User Story 5

- [ ] T039 [P] [US5] Crear migraciones y modelos de comercios en `models/merchant.go` y `models/merchant_branch.go` según data-model.md: `merchants.slug`, `merchants.logo_path`, `merchants.status`, `merchant_branches.city`, `merchant_branches.weekly_schedule`
- [ ] T040 [P] [US5] Crear migración y modelo de categorías en `models/category.go` según data-model.md: `categories.slug`, `categories.sort_order`
- [ ] T041 [P] [US5] Crear migración y modelo de beneficios en `models/benefit.go` y `models/benefit_branch.go` según data-model.md: `benefits.type`, `benefits.regular_price`, `benefits.discount_value`, `benefits.preferred_price`, `benefits.starts_at`, `benefits.ends_at`, `benefits.coupon_valid_hours`, `benefits.stock`, `benefits.status`, `benefits.approved_by`, `benefits.is_featured`, `benefits.weekly_schedule`, `benefits.approved_at`, `benefit_branch.branch_id`
- [ ] T042 [US5] Implementar el servicio de beneficios y el cálculo de ahorro en `services/benefits/service.go` según data-model.md: `benefits.max_redemptions_per_member`, `benefits.max_redemptions_per_day`, `benefits.no_accumulation`
- [ ] T043 [US5] Implementar policies de comercios y beneficios en `policies/merchant.go` y `policies/benefit.go`
- [ ] T044 [US5] Implementar la administración de comercios, sucursales y usuarios en `handlers/admin/merchants.go`, `handlers/admin/branches.go` y `handlers/admin/merchant_users.go`
- [ ] T045 [US5] Implementar la administración de categorías en `handlers/admin/categories.go`
- [ ] T046 [US5] Implementar la aprobación, rechazo y publicación de beneficios en `handlers/admin/benefits.go`
- [ ] T047 [US5] Registrar las rutas de administración en `routes/web.go` y añadirlas a `contracts/routes.md`
- [ ] T048 [P] [US5] Implementar subida y validación de logotipos e imágenes en `services/merchants/images.go` hacia el disco `public`
- [ ] T049 [P] [US5] Crear las páginas `Admin/Merchants/Index.vue`, `Admin/Merchants/Form.vue`, `Admin/Merchants/Show.vue` y `Admin/Benefits/Review.vue` en `resources/js/pages/`
- [ ] T050 [P] [US5] Crear las páginas `Admin/Categories/Index.vue` y `Admin/Branches/Form.vue` en `resources/js/pages/`
- [ ] T051 [US5] Crear el seeder de demostración con las diez categorías y SERINSMAQ LAVADERO en `database/seeders/demo_seeder.go`

**Punto de control**: Las historias 8 y 5 funcionan de forma independiente

---

## Fase 5: Historia 4 - Gestionar beneficiarios (Priority: P1)

**Rama y worktree**: `004-beneficiarios` · **Funcionalidad**: `specs/004-beneficiarios/`

**Objetivo**: Invitaciones, enlace de afiliación con aprobación, estados de membresía y aislamiento institucional

**Prueba independiente**: El administrador invita a un beneficiario, aprueba una solicitud del enlace, suspende una membresía y no accede a datos de otra institución

### Tests for User Story 4

- [ ] T052 [P] [US4] Prueba de invitación y aprobación en `tests/feature/memberships_test.go`
- [ ] T053 [P] [US4] Prueba de estados de membresía en `tests/unit/membership_status_test.go`: solo `active` habilita cupones
- [ ] T054 [P] [US4] Prueba de aislamiento institucional en `tests/feature/tenancy_test.go`: un administrador de la empresa A recibe 404 al acceder a la empresa B
- [ ] T055 [P] [US4] Prueba de cuenta única por correo en `tests/feature/memberships_test.go`: una segunda institución añade membresía sin duplicar usuario

### Implementation for User Story 4

- [ ] T056 [P] [US4] Crear migraciones y modelos de organizaciones en `models/organization.go` y `models/benefit_program.go` según data-model.md: `organizations.kind`, `organizations.email`, `organizations.tax_id`, `organizations.status`, `organizations.enrollment_token`, `benefit_programs.kind`
- [ ] T057 [P] [US4] Crear migraciones y modelos de membresías en `models/organization_membership.go`, `models/invitation.go` y `models/enrollment_request.go` según data-model.md: `organization_memberships.user_id`, `organization_memberships.status`, `organization_memberships.email`, `invitations.token`, `invitations.invited_by`, `invitations.expires_at`, `enrollment_requests.status`, `enrollment_requests.reviewed_by`, `enrollment_requests.rejection_reason`, `invitations.expires_at`, `enrollment_requests.status`
- [ ] T058 [US4] Implementar el servicio de membresías en `services/memberships/service.go`: invitar, solicitar, aprobar, rechazar, activar, suspender y desactivar con auditoría
- [ ] T059 [US4] Implementar policies de institución en `policies/organization.go`
- [ ] T060 [US4] Implementar la gestión de beneficiarios en `handlers/organization/members.go`, `handlers/organization/invitations.go` y `handlers/organization/enrollment.go`
- [ ] T061 [US4] Implementar panel empresarial mínimo en `handlers/organization/dashboard.go` y página `Organization/Dashboard.vue` en `resources/js/pages/`
- [ ] T062 [P] [US4] Crear las páginas `Organization/Members/Index.vue`, `Organization/Members/Invite.vue` y `Organization/Members/Requests.vue` en `resources/js/pages/`
- [ ] T063 [P] [US4] Crear el mailable de invitación y el de aprobación de membresía en `mails/` con vistas en `resources/views/mails/`
- [ ] T064 [US4] Añadir la página de solicitud de acceso por enlace `Auth/Enrollment.vue` en `resources/js/pages/` y su ruta en `routes/web.go`

**Punto de control**: Las historias 8, 5 y 4 funcionan de forma independiente

---

## Fase 6: Historia 1 - Explorar beneficios (Priority: P1) 🎯 MVP

**Rama y worktree**: `005-explorar-beneficios` · **Funcionalidad**: `specs/005-explorar-beneficios/`

**Objetivo**: Portal del beneficiario con inicio, catálogo con filtros y búsqueda, detalle de comercio y de beneficio

**Prueba independiente**: Un beneficiario con membresía activa busca, filtra y consulta un beneficio; las promociones vencidas no aparecen

### Tests for User Story 1

- [ ] T065 [P] [US1] Prueba del catálogo en `tests/feature/catalog_test.go`: filtros por categoría, comercio, ciudad, tipo y disponibilidad, y búsqueda por nombre
- [ ] T066 [P] [US1] Prueba de visibilidad en `tests/feature/catalog_test.go`: beneficios suspendidos, vencidos o de comercio inactivo no aparecen
- [ ] T067 [P] [US1] Prueba de acceso al portal en `tests/feature/beneficiary_access_test.go`: usuario sin membresía activa no entra

### Implementation for User Story 1

- [ ] T068 [US1] Implementar la consulta de catálogo en `services/benefits/catalog.go` con filtros validados contra listas permitidas
- [ ] T069 [US1] Implementar el portal del beneficiario en `handlers/beneficiary/home.go`, `handlers/beneficiary/benefits.go` y `handlers/beneficiary/merchants.go`
- [ ] T070 [US1] Implementar favoritos en `models/favorite.go` (según data-model.md: `favorites.user_id`, `favorites.benefit_id`), `services/benefits/favorites.go` y `handlers/beneficiary/favorites.go`
- [ ] T071 [US1] Añadir la comprobación de correo verificado y membresía activa a las rutas `/app` en `routes/web.go`
- [ ] T072 [P] [US1] Crear el diseño con navegación móvil de cinco entradas en `resources/js/layouts/Beneficiary.vue`
- [ ] T073 [P] [US1] Crear las páginas `Beneficiary/Home.vue`, `Beneficiary/Benefits/Index.vue`, `Beneficiary/Benefits/Show.vue`, `Beneficiary/Merchants/Show.vue` y `Beneficiary/Favorites.vue` en `resources/js/pages/`
- [ ] T074 [P] [US1] Crear los tipos de props del catálogo en `resources/js/types/catalog.ts`
- [ ] T075 [P] [US1] Implementar estados de carga, error, éxito y vacío en las páginas del portal con `resources/js/components/Status.vue`

**Punto de control**: La historia 1 funciona de forma independiente (MVP de exploración)

---

## Fase 7: Historia 2 - Obtener cupón (Priority: P1)

**Rama y worktree**: `006-obtener-cupon` · **Funcionalidad**: `specs/006-obtener-cupon/`

**Objetivo**: Generación de cupones con verificaciones, código único, QR, código alfanumérico, vigencia y estados

**Prueba independiente**: Un beneficiario habilitado obtiene un cupón con QR y código; uno sin membresía activa o con límites agotados recibe un rechazo claro

### Tests for User Story 2

- [ ] T076 [P] [US2] Prueba de generación en `tests/feature/coupon_issue_test.go`: crea cupón con vencimiento a 48 horas
- [ ] T077 [P] [US2] Prueba de rechazos en `tests/feature/coupon_issue_test.go`: membresía inactiva, cupos agotados, fuera de horario y límites alcanzados
- [ ] T078 [P] [US2] Prueba de concurrencia de límites en `tests/integration/coupon_limits_test.go`: generaciones simultáneas no superan el límite por beneficiario

### Implementation for User Story 2

- [ ] T079 [US2] Crear migración y modelo de cupones en `models/coupon.go` según data-model.md: `coupons.id`, `coupons.code_encrypted`, `coupons.code_hash`, `coupons.status`, `coupons.organization_membership_id`, `coupons.benefit_id`, `coupons.generated_at`, `coupons.expires_at`, `coupons.used_at`, `coupons.cancelled_at`
- [ ] T080 [US2] Implementar la generación de código y su hash en `services/coupons/code.go` según `contracts/coupon.md`
- [ ] T081 [US2] Implementar la generación del cupón en `services/coupons/issue.go`: transacción con bloqueo de la membresía y todas las verificaciones de `contracts/coupon.md`
- [ ] T082 [US2] Validar la librería de QR (`github.com/skip2/go-qrcode`) y generar la imagen con contenido `CLUBMAS-1:<código>` en `services/coupons/qr.go`
- [ ] T083 [US2] Implementar el controlador en `handlers/beneficiary/coupons.go` con listado por estado, detalle, QR y cancelación
- [ ] T084 [US2] Implementar la policy de propiedad del cupón en `policies/coupon.go`
- [ ] T085 [P] [US2] Crear las páginas `Beneficiary/Coupons/Index.vue` y `Beneficiary/Coupons/Show.vue` en `resources/js/pages/`
- [ ] T086 [P] [US2] Crear los tipos de props de cupones en `resources/js/types/coupon.ts`

**Punto de control**: Las historias 1 y 2 funcionan juntas; el beneficiario obtiene su cupón

---

## Fase 8: Historia 3 - Canjear cupón (Priority: P1)

**Rama y worktree**: `007-canjear-cupon` · **Funcionalidad**: `specs/007-canjear-cupon/`

**Objetivo**: El operador valida por QR o código y confirma un canje único, con rechazo de todos los casos inválidos

**Prueba independiente**: Un operador autorizado canjea un cupón; un segundo intento, incluido uno simultáneo, se rechaza

### Tests for User Story 3

- [ ] T087 [P] [US3] Prueba de consulta y confirmación en `tests/feature/redemption_test.go`
- [ ] T088 [P] [US3] Prueba de concurrencia en `tests/integration/redemption_concurrency_test.go`: 20 confirmaciones simultáneas producen un solo canje
- [ ] T089 [P] [US3] Prueba de rechazos en `tests/feature/redemption_rejections_test.go`: `used`, `expired`, `cancelled`, `wrong_merchant`, `wrong_branch`, `membership_inactive`, `benefit_unavailable`, `merchant_inactive`
- [ ] T090 [P] [US3] Prueba de autorización de operador en `tests/feature/redemption_test.go`: usuario sin rol recibe 403
- [ ] T091 [P] [US3] Prueba de QR sin datos personales en `tests/unit/coupon_qr_test.go`: el contenido solo contiene el prefijo y el código

### Implementation for User Story 3

- [ ] T092 [US3] Crear migración y modelo de canjes en `models/redemption.go` según data-model.md: `redemptions.coupon_id` (único), `redemptions.coupon_id`, `redemptions.merchant_branch_id`, `redemptions.redeemed_by`, `redemptions.redeemed_at`, `redemptions.amount_saved`
- [ ] T093 [US3] Implementar la consulta de validez en `services/coupons/validate.go` con los códigos de razón de `contracts/coupon.md`
- [ ] T094 [US3] Implementar la confirmación en `services/coupons/redeem.go`: transacción con `LockForUpdate`, actualización condicionada e inserción del canje con auditoría
- [ ] T095 [US3] Implementar los controladores en `handlers/merchant/coupons.go` y la policy de operador en `policies/redemption.go`
- [ ] T096 [US3] Validar la librería de lectura de QR y crear el componente de escaneo por cámara en `resources/js/components/CouponScanner.vue` (prueba técnica 6 de `research.md`)
- [ ] T097 [US3] Crear la página de inicio del portal de comercio en `handlers/merchant/dashboard.go` y `resources/js/pages/Merchant/Dashboard.vue`, con el acceso a la validación de cupones; los indicadores del comercio llegan con la historia 9 (T131)
- [ ] T098 [P] [US3] Crear las páginas `Merchant/Coupons/Scan.vue` y `Merchant/Coupons/Result.vue` en `resources/js/pages/`

**Punto de control**: Circuito completo: obtener, presentar y canjear un cupón

---

## Fase 9: Historia 6 - Landing pública y solicitud comercial (Priority: P1)

**Rama y worktree**: `008-landing` · **Funcionalidad**: `specs/008-landing/`

**Objetivo**: Landing responsive con todas sus secciones, SEO, formulario de solicitud y revisión por el superadministrador

**Prueba independiente**: Un visitante navega la landing desde el móvil, envía una solicitud y el superadministrador la aprueba

### Tests for User Story 6

- [ ] T099 [P] [US6] Prueba de contenido de la landing en `tests/feature/landing_test.go`: secciones y textos obligatorios presentes en el HTML
- [ ] T100 [P] [US6] Prueba de solicitud comercial en `tests/feature/leads_test.go`: datos válidos crean la solicitud; datos inválidos no
- [ ] T101 [P] [US6] Prueba de SEO en `tests/feature/seo_test.go`: `/sitemap.xml`, `/robots.txt`, URL canónica y `Disallow` de paneles privados
- [ ] T102 [P] [US6] Prueba de categorías sin beneficios en `tests/feature/landing_test.go`: se ocultan o se marcan como próximas

### Implementation for User Story 6

- [ ] T103 [US6] Crear migración y modelo de solicitudes en `models/commercial_lead.go` según data-model.md: `commercial_leads.kind`, `commercial_leads.trade_name`, `commercial_leads.email`, `commercial_leads.approximate_beneficiaries`, `commercial_leads.status`
- [ ] T104 [US6] Crear migración y modelo de ajustes del sitio en `models/site_setting.go` según data-model.md: `site_settings.key`, `site_settings.value`
- [ ] T105 [US6] Implementar las vistas de la landing en `resources/views/public/home.html` con HTML semántico y etiquetas de Open Graph
- [ ] T106 [US6] Implementar metadatos por página, URL canónica, mapa del sitio y robots en `handlers/public/seo.go` y `handlers/public/landing.go`
- [ ] T107 [US6] Implementar el formulario de solicitud con validación y límite de envíos en `handlers/public/leads.go`
- [ ] T108 [US6] Implementar la revisión de solicitudes en `handlers/admin/leads.go`: aprobar crea la organización e invita al responsable
- [ ] T109 [US6] Implementar la administración de contenido público en `handlers/admin/site_settings.go` y página `Admin/Content.vue` en `resources/js/pages/`
- [ ] T110 [US6] Crear el mailable de afiliación empresarial y el de incorporación de comercio en `mails/`
- [ ] T111 [US6] Implementar las páginas públicas de comercio y beneficio en `resources/views/public/merchant.html` y `resources/views/public/benefit.html`

**Punto de control**: Las ocho historias P1 funcionan

---

## Fase 10: Historia 7 - Gestionar suscripciones y pagos (Priority: P1)

**Rama y worktree**: `009-suscripciones-facturacion` · **Funcionalidad**: `specs/009-suscripciones-facturacion/`

**Objetivo**: Prueba de 30 días, aceptación comercial, tarifas por empresa, cierre de períodos, registro interno de facturación y pagos manuales

**Prueba independiente**: Se habilita una institución, se cierra un período con 100 membresías activas y el registro es Gs. 1.000.000

### Tests for User Story 7

- [ ] T112 [P] [US7] Prueba de estados de suscripción en `tests/unit/subscription_status_test.go`: transiciones de `data-model.md` sección 5
- [ ] T113 [P] [US7] Prueba de cálculo de facturación en `tests/integration/billing_test.go`: 100 activas y 20 suspendidas facturan Gs. 1.000.000
- [ ] T114 [P] [US7] Prueba de cambios de tarifa en `tests/integration/billing_test.go`: un período cerrado no cambia
- [ ] T115 [P] [US7] Prueba de bloqueo por suscripción en `tests/feature/billing_test.go`: suscripción vencida impide obtener cupones
- [ ] T116 [P] [US7] Prueba de pagos manuales en `tests/feature/payments_test.go`

### Implementation for User Story 7

- [ ] T117 [P] [US7] Crear migración y modelo de tarifas en `models/pricing_plan.go` según data-model.md: `pricing_plans.price_per_member`, `pricing_plans.starts_at`, `pricing_plans.ends_at`, `pricing_plans.organization_id`
- [ ] T118 [P] [US7] Crear migración y modelo de suscripciones en `models/subscription.go` según data-model.md: `subscriptions.status`, `subscriptions.trial_started_at`, `subscriptions.trial_ends_at`, `subscriptions.commercial_acceptance_at`, `subscriptions.cutoff_day`, `subscriptions.accepted_by`
- [ ] T119 [P] [US7] Crear migraciones y modelos de períodos, registros y pagos en `models/billing_period.go`, `models/billing_record.go` y `models/payment.go` según data-model.md: `billing_periods.starts_on`, `billing_periods.ends_on`, `billing_records.billable_members`, `billing_records.amount`, `billing_records.is_internal`, `payments.amount`, `payments.paid_on`, `payments.method`, `payments.receipt_path`
- [ ] T120 [US7] Implementar el servicio de suscripciones en `services/billing/subscriptions.go`
- [ ] T121 [US7] Implementar el cierre de períodos en `services/billing/periods.go`: cuenta solo membresías `active` en la fecha de corte y copia la tarifa vigente
- [ ] T122 [US7] Programar el cierre diario a las 00:05 de America/Asuncion en `commands/schedule.go`
- [ ] T123 [US7] Implementar la administración de suscripciones, tarifas, facturación y pagos en `handlers/admin/subscriptions.go`, `handlers/admin/pricing.go` y `handlers/admin/billing.go`
- [ ] T124 [US7] Implementar la vista de suscripción para la empresa en `handlers/organization/subscription.go`
- [ ] T125 [US7] Crear el mailable de próximo vencimiento de prueba en `mails/` y programar su envío
- [ ] T165 [US7] Completar el panel empresarial en `handlers/organization/dashboard.go` y `resources/js/pages/Organization/Dashboard.vue`: cupones utilizados, ahorro total verificable, estado de la suscripción y próxima fecha de facturación (FR-058)
- [ ] T126 [P] [US7] Crear las páginas `Admin/Subscriptions/Form.vue`, `Admin/Billing/Index.vue` y `Organization/Subscription.vue` en `resources/js/pages/`

**Punto de control**: Todo el MVP P1 funciona

---

## Fase 11: Historia 9 - Informes empresariales y paneles (Priority: P2)

**Rama y worktree**: `010-informes` · **Funcionalidad**: `specs/010-informes/`

**Objetivo**: Panel e informes agregados por institución, panel de comercio e indicadores generales

**Prueba independiente**: Los informes de una institución coinciden con sus canjes y nunca muestran datos de otra

### Tests for User Story 9

- [ ] T127 [P] [US9] Prueba de informes por institución en `tests/feature/reports_test.go`: filtro por período y ahorro igual a la suma de canjes
- [ ] T128 [P] [US9] Prueba de aislamiento en informes en `tests/feature/reports_test.go`: sin datos de otras instituciones
- [ ] T129 [P] [US9] Prueba de indicadores generales en `tests/feature/admin_metrics_test.go`

### Implementation for User Story 9

- [ ] T130 [US9] Implementar los informes agregados en `services/reports/organization.go`: adopción, utilización, ahorro, categorías y evolución mensual
- [ ] T131 [US9] Implementar las estadísticas de comercio en `services/reports/merchant.go`
- [ ] T132 [US9] Implementar los indicadores generales en `services/reports/platform.go`: empresas, comercios, beneficiarios, cupones, ingresos recurrentes y conversión
- [ ] T133 [US9] Implementar el controlador de informes en `handlers/organization/reports.go`
- [ ] T134 [US9] Implementar la página de indicadores en `handlers/admin/dashboard.go`
- [ ] T135 [P] [US9] Crear la página `Organization/Reports.vue` en `resources/js/pages/`
- [ ] T136 [P] [US9] Crear la página `Admin/Dashboard.vue` en `resources/js/pages/`

**Punto de control**: Las historias P1 y la historia 9 funcionan

---

## Fase 12: Historia 10 - Gestionar promociones desde el comercio (Priority: P2)

**Rama y worktree**: `011-promociones-comercio` · **Funcionalidad**: `specs/011-promociones-comercio/`

**Objetivo**: El administrador de comercio crea y edita beneficios con restricciones, siempre sujetos a aprobación

**Prueba independiente**: Un beneficio creado por un comercio queda oculto hasta ser aprobado

### Tests for User Story 10

- [ ] T137 [P] [US10] Prueba de creación desde el comercio en `tests/feature/merchant_benefits_test.go`: queda `pending_approval`
- [ ] T138 [P] [US10] Prueba de edición de un beneficio aprobado en `tests/feature/merchant_benefits_test.go`: vuelve a `pending_approval`
- [ ] T139 [P] [US10] Prueba de aislamiento de comercio en `tests/feature/merchant_benefits_test.go`: administrador de un comercio no edita otro

### Implementation for User Story 10

- [ ] T140 [US10] Implementar el servicio de gestión de beneficios del comercio en `services/benefits/merchant.go`
- [ ] T141 [US10] Implementar el controlador en `handlers/merchant/benefits.go` y la policy en `policies/merchant_benefit.go`
- [ ] T142 [US10] Implementar la gestión de perfil, sucursales y operadores desde el comercio en `handlers/merchant/profile.go`
- [ ] T143 [P] [US10] Crear las páginas `Merchant/Benefits/Index.vue`, `Merchant/Benefits/Form.vue`, `Merchant/Profile.vue` y `Merchant/Branches.vue` en `resources/js/pages/`

**Punto de control**: Las historias P1, 9 y 10 funcionan

---

## Fase 13: Historia 11 - Importación masiva de beneficiarios (Priority: P2)

**Rama y worktree**: `012-importacion-beneficiarios` · **Funcionalidad**: `specs/012-importacion-beneficiarios/`

**Objetivo**: Importación CSV y Excel con vista previa, errores por fila, duplicados, confirmación y baja masiva

**Prueba independiente**: Un archivo con filas válidas, duplicadas e inválidas muestra la vista previa y al confirmar solo importa las válidas

### Tests for User Story 11

- [ ] T144 [P] [US11] Prueba de vista previa CSV en `tests/integration/import_test.go`: errores por fila según `contracts/beneficiary-import.md`
- [ ] T145 [P] [US11] Prueba de confirmación en `tests/integration/import_test.go`: solo filas válidas, sin cuentas duplicadas
- [ ] T146 [P] [US11] Prueba de aislamiento en `tests/integration/import_test.go`: una vista previa no se confirma desde otra institución
- [ ] T147 [P] [US11] Prueba de baja masiva en `tests/integration/import_test.go`

### Implementation for User Story 11

- [ ] T148 [US11] Validar la librería Excel (`github.com/xuri/excelize/v2`) e implementar el lector de CSV y Excel en `services/memberships/import_reader.go`
- [ ] T149 [US11] Implementar la validación por fila y la vista previa en `services/memberships/import_preview.go` con los códigos de error del contrato
- [ ] T150 [US11] Implementar la confirmación y la baja masiva en `services/memberships/import_commit.go`
- [ ] T151 [US11] Implementar el controlador en `handlers/organization/imports.go`
- [ ] T152 [US11] Implementar la exportación CSV de beneficiarios en `handlers/organization/export.go`, permitida únicamente a usuarios con rol `org_admin` en esa institución
- [ ] T153 [P] [US11] Crear las páginas `Organization/Members/Import.vue` y `Organization/Members/ImportPreview.vue` en `resources/js/pages/`

**Punto de control**: Las once historias funcionan

---

## Fase 14: Pulido y transversales

**Propósito**: Ajustes que afectan a varias historias

- [ ] T166 Crear la prueba de rendimiento en `tests/performance/load_test.go`: genera un cupón en menos de 30 s, valida uno en menos de 10 s y soporta 500 beneficiarios y 20 canjes por minuto (SC-001, SC-002, SC-007)
- [ ] T154 [P] Ejecutar los ocho escenarios de `quickstart.md` y corregir los fallos encontrados
- [ ] T155 [P] Revisar accesibilidad WCAG 2.2 AA en todas las páginas y corregir contrastes, etiquetas y navegación por teclado en `resources/js/pages/` y `resources/views/public/`
- [ ] T156 [P] Revisar que ningún registro, mensaje de error ni QR exponga datos personales en `services/` y `handlers/`
- [ ] T157 [P] Verificar el rendimiento móvil de la landing con la herramienta de medición de Google (SC-010) en `resources/views/public/home.html`
- [ ] T158 [P] Revisar la gestión de sesiones, CSRF, límites de tasa y cookies seguras en todo el grupo `web` y comprobar que `mails/` solo contiene correos transaccionales (FR-065)
- [ ] T159 [P] Comprobar los estados de carga, error, éxito y vacío en todas las páginas de `resources/js/pages/`
- [ ] T160 Verificar que `AGENTS.md` indica Nginx como proxy inverso, en línea con la constitución
- [ ] T161 Documentar la limitación del framework en beta y el procedimiento de actualización en `docs/adr/0001-laravel-go.md`
- [ ] T162 Comprobar `docker compose up` con Nginx y el health check `/up` en `docker/compose.yml`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Configuración (Fase 1)**: Sin dependencias
- **Base (Fase 2)**: Depende de la Fase 1; bloquea todas las historias
- **Historias (Fases 3 a 13)**: Dependen de la Base
- **Pulido (Fase 14)**: Depende de todas las historias

### User Story Dependencies

- **Historia 8 (autenticación)**: Sin dependencias de otras historias
- **Historia 5 (comercios)**: Depende de la 8 (roles y policies)
- **Historia 4 (beneficiarios)**: Depende de la 8
- **Historia 1 (explorar)**: Depende de la 4 y la 5
- **Historia 2 (obtener cupón)**: Depende de la 1
- **Historia 3 (canjear)**: Depende de la 2
- **Historia 6 (landing)**: Depende de la 5 (beneficio destacado) y la 8
- **Historia 7 (suscripciones)**: Depende de la 4
- **Historia 9 (informes)**: Depende de la 3 y la 7
- **Historia 10 (promociones)**: Depende de la 5
- **Historia 11 (importación)**: Depende de la 4

Las historias 4 y 5 pueden desarrollarse en paralelo; también la 6 con las historias 1 a 3, y la 7 con las historias 1 a 3.

### Within Each User Story

- Primero las pruebas (deben fallar antes de implementar)
- Modelos antes que servicios
- Servicios antes que controladores
- Controladores antes que páginas

### Parallel Opportunities

- T002 y T003, T004 y T005, T013 a T015, T017 a T019 (fases 1 y 2)
- T039 a T041 (modelos de comercios y beneficios)
- T056 y T057 (modelos de organizaciones y membresías)
- T117 a T119 (modelos de facturación)
- Las páginas Vue marcadas [P] dentro de cada historia
- Las pruebas marcadas [P] dentro de cada historia

---

## Parallel Example: User Story 3

```bash
# Pruebas de la historia 3, en paralelo:
Task: "T087 Prueba de consulta y confirmación en tests/feature/redemption_test.go"
Task: "T088 Prueba de concurrencia en tests/integration/redemption_concurrency_test.go"
Task: "T089 Prueba de rechazos en tests/feature/redemption_rejections_test.go"

# Después, en paralelo:
Task: "T096 Componente de escaneo por cámara en resources/js/components/CouponScanner.vue"
Task: "T098 Páginas Merchant/Coupons/Scan.vue y Merchant/Coupons/Result.vue"
```

---

## Implementation Strategy

### MVP First (Historia 8 + 5 + 4 + 1 + 2 + 3)

1. Completar la Fase 1 y la Fase 2
2. Completar las historias 8, 5 y 4 (acceso, comercios, beneficiarios)
3. Completar las historias 1, 2 y 3 (circuito completo del cupón)
4. **DETENERSE Y VALIDAR** con los escenarios V2 a V5 de `quickstart.md`
5. El resto de las historias P1 (6 y 7) completa la oferta comercial

### Incremental Delivery

1. Base lista
2. Añadir cada historia, probarla de forma independiente e integrarla a `main` con autorización
3. Las historias P2 (9, 10, 11) se incorporan después

### Parallel Team Strategy

1. El equipo completa juntas la Fase 1 y la Fase 2
2. Después: desarrollador A en las historias 8 y 4; desarrollador B en la historia 5; desarrollador C en la historia 6
3. Las historias 1 a 3 se desarrollan en secuencia
4. Cada historia se integra por separado, con merges en secuencia

---

## Notes

- [P] = archivos distintos, sin dependencias
- [Story] vincula la tarea con su historia de usuario
- Verificar que las pruebas fallan antes de implementar
- Hacer un commit por tarea o grupo lógico, con Conventional Commits
- Detenerse en cada punto de control para validar la historia
