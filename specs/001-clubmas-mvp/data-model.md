# Modelo de datos: Club Más MVP

**Fecha**: 2026-12-06
**Spec**: [spec.md](spec.md) · **Investigación**: [research.md](research.md)

Convenciones (verificadas en la documentación de Laravel Go): tablas en snake_case plural;
claves primarias `id` bigint autoincremental, salvo donde se indica; columnas `created_at` y
`updated_at`; importes en guaraníes como `bigint`; estados como texto con constantes; los campos
opcionales son nulos. Todas las tablas de tenant llevan `organization_id` o `merchant_id` y toda
consulta protegida los filtra en el servidor (FR-063).

## 1. Cuentas y acceso

### users

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| name | string | Obligatorio, máx. 100 |
| email | string | Único, obligatorio, minúsculas |
| email_verified_at | timestamp nullable | |
| password | string | Hash bcrypt; nunca se serializa |
| remember_token | string nullable | |
| is_superadmin | bool | Por defecto `false` |
| created_at, updated_at | timestamp | |

Índices: único en `email`.

### roles

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| name | string | Único (`superadmin`, `org_admin`, `merchant_admin`, `merchant_operator`, `beneficiary`) |
| label | string | |
| created_at, updated_at | timestamp | |

### permissions

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| name | string | Único (`benefits.publish`, `billing.manage`, ...) |

### role_permissions

`role_id` FK roles, `permission_id` FK permissions; clave primaria compuesta.

### user_roles

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| user_id | FK users | |
| role_id | FK roles | |
| organization_id | FK organizations nullable | Contexto institución; nulo en roles de plataforma |
| merchant_id | FK merchants nullable | Contexto comercio |
| created_at, updated_at | timestamp | |

Único en (`user_id`, `role_id`, `organization_id`, `merchant_id`).

## 2. Instituciones y membresías

### organizations

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| kind | string | `company`, `institution`, `cooperative` |
| trade_name | string | Obligatorio |
| legal_name | string | Obligatorio |
| tax_id | string | RUC; obligatorio para empresas |
| contact_name | string | Responsable |
| email | string | Único |
| phone | string | |
| status | string | `pending`, `active`, `suspended`, `cancelled` |
| approximate_beneficiaries | int nullable | |
| enrollment_token | string | Único; token del enlace de afiliación (aleatorio) |
| created_at, updated_at | timestamp | |

### benefit_programs

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| organization_id | FK organizations | |
| kind | string | `employees`, `customers`, `partners` |
| name | string | |
| created_at, updated_at | timestamp | |

Una organización tiene al menos un programa. La suscripción pertenece a la organización.

### organization_memberships

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| benefit_program_id | FK benefit_programs | |
| organization_id | FK organizations | Desnormalizado para aislar consultas |
| user_id | FK users nullable | Nulo hasta que la persona se registra |
| email | string | Minúsculas |
| status | string | `pending`, `active`, `suspended`, `deactivated`, `expired` |
| activated_at, suspended_at, deactivated_at | timestamp nullable | |
| created_at, updated_at | timestamp | |

Único en (`organization_id`, `email`). Reglas:

- `active` es el único estado almacenado que permite generar y canjear cupones, y solo mientras la
  suscripción de la organización esté habilitada (ver `subscriptions`).
- «Vencida» no se almacena: una membresía `active` se muestra como Vencida cuando la suscripción
  de su organización está Vencida, Suspendida o Cancelada, y vuelve a mostrarse Activa cuando la
  suscripción se regulariza.
- Solo las membresías `active` de organizaciones con suscripción habilitada en la fecha de corte
  se facturan.

### invitations

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| organization_id | FK organizations | |
| benefit_program_id | FK benefit_programs | |
| email | string | |
| token | string | Único, aleatorio |
| invited_by | FK users | |
| expires_at | timestamp | 7 días |
| accepted_at | timestamp nullable | |
| created_at, updated_at | timestamp | |

### enrollment_requests

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| organization_id | FK organizations | |
| benefit_program_id | FK benefit_programs | |
| email | string | |
| name | string | |
| status | string | `pending`, `approved`, `rejected` |
| reviewed_by | FK users nullable | |
| reviewed_at | timestamp nullable | |
| rejection_reason | string nullable | |
| created_at, updated_at | timestamp | |

Aprobada crea o completa una `organization_memberships` con estado `active`.

## 3. Comercios y beneficios

### merchants

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| name | string | |
| slug | string | Único; URL descriptiva |
| logo_path | string nullable | Disco `public` |
| description | text | |
| contact_phone, contact_email | string nullable | |
| status | string | `active`, `inactive` |
| created_at, updated_at | timestamp | |

### merchant_branches

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| merchant_id | FK merchants | |
| name | string | |
| address | string | |
| city | string | |
| weekly_schedule | JSON | Días y franjas horarias |
| created_at, updated_at | timestamp | |

### categories

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| name | string | Único |
| slug | string | Único |
| sort_order | int | |
| created_at, updated_at | timestamp | |

### benefits

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| merchant_id | FK merchants | |
| category_id | FK categories | |
| title | string | |
| description | text | |
| type | string | `percentage`, `fixed_amount`, `preferred_price`, `promotion`, `free`, `courtesy` |
| regular_price | bigint nullable | Gs. |
| discount_value | bigint nullable | Porcentaje o importe según `type` |
| preferred_price | bigint nullable | Gs. |
| conditions | text | |
| starts_at, ends_at | timestamp | Vigencia |
| weekly_schedule | JSON nullable | Días y horarios |
| coupon_valid_hours | int | Por defecto 48 |
| max_redemptions_per_member | int nullable | |
| max_redemptions_per_day | int nullable | |
| stock | int nullable | Cupos totales |
| no_accumulation | bool | Por defecto `false` |
| is_featured | bool | Beneficio destacado de la landing |
| status | string | `draft`, `pending_approval`, `rejected`, `published`, `suspended`, `archived` |
| approved_by | FK users nullable | Superadministrador |
| approved_at | timestamp nullable | |
| created_by | FK users | |
| created_at, updated_at | timestamp | |

### benefit_branch

`benefit_id` FK, `branch_id` FK; clave primaria compuesta. Sucursales habilitadas.

Transiciones de `benefits.status`:

- `draft` → `pending_approval` (el comercio lo envía).
- `pending_approval` → `published` (aprueba Club Más) o → `rejected`.
- `published` → `suspended` → `published`; `published` → `archived`.
- Toda edición de un beneficio `published` lo devuelve a `pending_approval` y lo oculta del catálogo.
- Un beneficio está disponible si `status = published`, `ends_at` futuro y el comercio está `active`.

Cálculo del ahorro visible: porcentaje → `regular_price × discount_value / 100`; importe fijo →
`discount_value`; precio preferencial → `regular_price − preferred_price`; gratuito/cortesía →
`regular_price`.

## 4. Cupones y canjes

### coupons

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | uuid PK | UUID v7 generado por el framework |
| organization_membership_id | FK organization_memberships | |
| benefit_id | FK benefits | |
| code_encrypted | texto cifrado | Código alfanumérico, `crypt.Encrypted[string]` |
| code_hash | string | SHA-256 del código; único |
| status | string | `generated`, `used`, `cancelled` (vencido se deriva de `expires_at`) |
| generated_at | timestamp | |
| expires_at | timestamp | `generated_at + coupon_valid_hours` |
| used_at | timestamp nullable | |
| cancelled_at | timestamp nullable | |
| created_at, updated_at | timestamp | |

Índices: único en `code_hash`; en (`organization_membership_id`, `status`); en (`benefit_id`, `status`).

### redemptions

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| coupon_id | FK coupons | Único: un canje por cupón |
| merchant_branch_id | FK merchant_branches | |
| redeemed_by | FK users | Operador |
| redeemed_at | timestamp | |
| amount_saved | bigint | Gs. calculados al confirmar |
| created_at, updated_at | timestamp | |

Reglas de integridad:

- La confirmación es una transacción con `LockForUpdate` sobre el cupón y actualización
  condicionada a `status = generated` y `expires_at > ahora`.
- Se rechaza si la membresía no está `active`, la suscripción no está habilitada, el beneficio no
  está disponible, el comercio está inactivo o la sucursal no está habilitada.
- El código se normaliza (mayúsculas, sin guiones) antes de calcular el hash.

## 5. Suscripciones y facturación

### pricing_plans

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| organization_id | FK organizations nullable | Nulo = tarifa general |
| benefit_program_kind | string nullable | Tarifa diferenciada por tipo de programa |
| price_per_member | bigint | Gs. por empleado habilitado al mes |
| starts_at, ends_at | timestamp nullable | Vigencia; histórico de tarifas |
| created_at, updated_at | timestamp | |

### subscriptions

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| organization_id | FK organizations | Único: una por organización |
| status | string | Almacenado: `pending`, `trialing`, `active`, `suspended`, `cancelled`. `expired` es un estado derivado |
| trial_started_at | timestamp nullable | Cuando se habilita efectivamente el servicio |
| trial_ends_at | timestamp nullable | `trial_started_at + 30 días` |
| commercial_acceptance_at | timestamp nullable | Aceptación comercial registrada |
| accepted_by | FK users nullable | |
| cutoff_day | int | Día de corte, 1–28; por defecto 1 |
| created_at, updated_at | timestamp | |

Transiciones almacenadas: `pending` → `trialing` (habilitación) → `active` (con aceptación
comercial) → `suspended` / `cancelled`; `suspended` → `active` al regularizarse. Estado derivado:
una suscripción `trialing` cuya `trial_ends_at` ya pasó y sin aceptación comercial se muestra y se
trata como `expired`, sin escribir ese valor (decisión D-07 de `research.md`). `pending`,
`expired`, `suspended` y `cancelled` bloquean los beneficios de la organización; solo `trialing`
no vencida y `active` los habilitan.

### billing_periods

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| subscription_id | FK subscriptions | |
| starts_on, ends_on | date | Período mensual según `cutoff_day` |
| status | string | `open`, `closed` |
| closed_at | timestamp nullable | |
| created_at, updated_at | timestamp | |

Único en (`subscription_id`, `starts_on`).

### billing_records

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| billing_period_id | FK billing_periods | |
| billable_members | int | Membresías `active` en la fecha de corte |
| price_per_member | bigint | Tarifa vigente copiada |
| amount | bigint | `billable_members × price_per_member` |
| is_internal | bool | Siempre `true` en el MVP: no es factura tributaria |
| created_at, updated_at | timestamp | |

### payments

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| billing_record_id | FK billing_records | |
| amount | bigint | |
| paid_on | date | |
| method | string | `transfer`, `cash`, `other` |
| receipt_path | string nullable | Comprobante |
| registered_by | FK users | |
| created_at, updated_at | timestamp | |

Estado de pago del registro: pendiente si la suma de pagos < `amount`; pagado en caso contrario.

## 6. Comercio, contenido y trazabilidad

### commercial_leads

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| kind | string | `organization`, `merchant` |
| trade_name, legal_name, tax_id, contact_name | string | |
| email, phone | string | |
| approximate_beneficiaries | int nullable | |
| program_kind | string nullable | |
| message | text nullable | |
| status | string | `new`, `approved`, `rejected` |
| reviewed_by | FK users nullable | |
| reviewed_at | timestamp nullable | |
| organization_id | FK organizations nullable | Creada al aprobar |
| created_at, updated_at | timestamp | |

### notifications

| Campo | Tipo | Reglas |
| --- | --- | --- |
| id | bigint PK | |
| user_id | FK users nullable | Nulo si el destinatario aún no tiene cuenta |
| recipient_email | string | Obligatorio |
| kind | string | Tipo de correo transaccional |
| subject | string | |
| sent_at | timestamp | |

Un registro por correo transaccional enviado; nunca incluye más datos personales que el correo
del destinatario.

### audit_logs

`id`, `user_id` FK nullable, `action`, `auditable_type`, `auditable_id`, `organization_id` FK
nullable, `merchant_id` FK nullable, `details` JSON, `ip` string nullable, `created_at`. Solo
inserción; los detalles nunca incluyen datos personales innecesarios.

### favorites

`user_id` FK, `benefit_id` FK; clave primaria compuesta.

### site_settings

`id`, `key` único, `value` JSON: contacto, redes sociales, textos legales y beneficio destacado
de la landing, editables por el superadministrador.

## 7. Datos de demostración

El seeder crea, marcados como demostración: 10 categorías, el comercio SERINSMAQ LAVADERO con una
sucursal y el beneficio destacado (Gs. 80.000, 10%, Gs. 72.000, categoría Automotor), dos
organizaciones ficticias con suscripciones y beneficiarios de prueba, y un superadministrador.
Hospicenter y Cooperativa Nazareth no aparecen en ningún dato ni en el sitio público.
