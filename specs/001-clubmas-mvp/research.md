# Research: Club Más MVP

**Fecha**: 2026-12-06
**Propósito**: Resolver las decisiones técnicas del plan consultando la documentación oficial de
Laravel Go (https://laravel.com/go/docs) antes de comprometer la arquitectura, como exige el
principio III de la constitución.

## Resumen de verificación del framework

Lo siguiente se comprobó directamente en la documentación oficial (versión 0.x, "Main"):

| Tema | API verificada | Documentación |
| --- | --- | --- |
| Estado del framework | En beta; versiones anteriores a 1.0 pueden incluir cambios incompatibles | /go/docs/installation |
| Versión de Go | Go 1.27 o superior | /go/docs/installation |
| Proyecto nuevo | `laravel new <nombre>`; módulo Go llamado `app`; incluye Inertia, React, TypeScript, Tailwind y Vite Plus | /go/docs/installation |
| Base de datos | PostgreSQL por defecto (`DATABASE_URL`); migraciones `laravel migrate`; pruebas con base de datos propia | /go/docs/installation, /go/docs/testing |
| Modelos | Structs Go sin clase base: `model.Query[T]()`, `model.Find`, `model.Create`, `model.Update`, `model.Delete`; `db:",default"`, `db:"-"`, relaciones con tag `model:"..."`; claves `int64` o `uuid.UUID` (v7) | /go/docs/models |
| Enum en texto | Tipo `string` con constantes; se usa directo en `WhereEq` y `db.Values` | /go/docs/models#enum-columns |
| Transacciones | `db.Transaction(ctx, func(ctx context.Context) error {...})`; pasar el `ctx` del callback a cada escritura | /go/docs/models#models-in-transactions |
| Bloqueo pesimista | `LockForUpdate()` dentro de una transacción | /go/docs/queries#pessimistic-locking |
| Consultas | `db.Table(...).WhereEq/WhereIn/WhereGroup/Sum/Count/Get[T]`; valores siempre como parámetros; nombres de columna validados (un error de nombre provoca pánico) | /go/docs/queries |
| Migraciones | Funciones en `database/migrations`, lista `migrations.All`, `schema.Create/Alter` con `schema.Blueprint`; solo avance, sin rollback | /go/docs/migrations |
| Autenticación | `auth.Session[models.User]{}` en el grupo `web`; `auth.Attempt`, `auth.Validate`, `auth.Login`, `auth.Logout`, `auth.UpdatePassword`; middleware `auth.Authenticate`, `auth.RedirectIfAuthenticated`; rutas con nombre `login`, `dashboard`, `password.reset`, `verification.notice`, `verification.verify` | /go/docs/authentication |
| Límite de intentos | `rate.Check`, `rate.Hit`, `rate.Clear`, `rate.PerMinute(n)` | /go/docs/authentication#throttling-login-attempts |
| Autorización | Policies como funciones que devuelven `auth.Ability[models.User]`; `auth.Authorize`, `auth.Can`, `auth.Deny`, `auth.DenyAsNotFound`; método `Authorize` en formularios | /go/docs/authorization |
| Validación | Struct con `json` tags + `Rules()` con `validation.For` y `rule.Field`; `r.Validate[T]()`; `model.Unique[T]()` | /go/docs/authentication, /go/docs/requests |
| Archivos | `*web.Upload` en el formulario; `upload.Open()`, `upload.ContentType()`, `upload.Store(r, storage.Use("public"), "dir")`; límite 16 MiB por formulario | /go/docs/requests#files |
| Sesiones | Driver `database` por defecto en proyectos nuevos; cookies cifradas; `SESSION_SECURE_COOKIE`, `SESSION_SAME_SITE=lax` | /go/docs/session |
| CSRF | Token de CSRF en la sesión, incluido en el grupo `web` | /go/docs/session, /go/docs/csrf |
| Inertia | `inertia.Middleware{Share, ErrorPage}`, `inertia.Render("Componente", inertia.Props{...})`, `inertia.RenderPage`, `inertia.Defer`; adaptadores React, Vue y Svelte | /go/docs/inertia |
| SSR de Inertia | Opcional (`INERTIA_SSR=true`, requiere un proceso Node adicional) | /go/docs/inertia#server-side-rendering |
| Vistas servidor | Motor `html/template` con autoescape, `web.View` | /go/docs/views |
| Correo | Mailables con `Build() mail.Message`, vistas propias, `mail.To(...).Queue(...)`; transportes `resend`, `ses`, `log`, `failover`; `MAIL_MAILER=log` por defecto | /go/docs/mail |
| Tareas programadas | `Schedule(ctx, *schedule.Schedule)` en `commands/schedule.go`, `s.Call("nombre", fn).DailyAt("HH:MM")`; horarios en UTC | /go/docs/scheduling |
| Colas | Driver `database` disponible (sin Redis) | /go/docs/queues |
| Pruebas | `tests.New(t)`, `client.Create(factories.User)`, `client.ActingAs(&user)`, aserciones `AssertOK`, `AssertForbidden`, `AssertInertia`, `AssertProp`, `AssertDatabaseCount`; `laraveltest.RefreshDatabase` | /go/docs/authorization#testing, /go/docs/inertia#testing-pages |
| Health check | Ruta `/up` integrada | /go/docs/installation#health-checks |
| Registros | `log/slog` estructurado (`slog.InfoContext(ctx, ...)`) | /go/docs/scheduling, /go/docs/logging |

## Decisiones

### D-01 — Origen del proyecto

- **Decisión**: crear el proyecto con `laravel new clubmas` (CLI oficial de Laravel) dentro del
  worktree de la primera funcionalidad, y fijar la versión del framework en `go.mod`.
- **Fundamento**: es la única forma garantizada de obtener la estructura, `bootstrap/app.go`,
  migraciones base, instrucciones `AGENTS.md` y la documentación versionada que el módulo
  incluye (`go.laravel.com`).
- **Alternativas**: armar la estructura a mano. Se descarta por riesgo de desviarse de las
  convenciones reales del framework.

### D-02 — Landing pública con vistas de servidor; aplicación con Inertia y Vue 3

- **Decisión**: la landing pública se renderiza con vistas `html/template` del servidor
  (`web.View`), con HTML semántico completo en la respuesta. Los portales privados (beneficiario,
  empresa, comercio, administración) usan Inertia con Vue 3.
- **Fundamento**: la landing exige SEO (FR-007) y contenido inmediato; las vistas de servidor lo
  resuelven sin un proceso Node extra. Los portales son interactivos y no se indexan, así que no
  necesitan SSR. Se evita `INERTIA_SSR` y su servidor Node adicional en el VPS único.
- **Alternativas**: Inertia con SSR para todo (un proceso Node más que operar y monitorizar) o
  Inertia sin SSR para la landing (HTML vacío al cargar, malo para SEO).

### D-03 — Vue 3 en lugar del React del proyecto base

- **Decisión**: sustituir el andamiaje React del proyecto nuevo por Vue 3 con TypeScript mediante
  el adaptador de Inertia para Vue, manteniendo Vite Plus y Tailwind.
- **Fundamento**: la constitución fija Vue 3 y shadcn-vue. La documentación de Laravel Go
  confirma que Inertia soporta React, Vue y Svelte; el lado servidor es independiente del
  framework de cliente.
- **Riesgo**: el andamiaje oficial trae React; el cambio a Vue es manual. **Prueba técnica
  obligatoria** antes de seguir (ver "Pruebas técnicas previas").

### D-04 — Identificadores y códigos de cupón

- **Decisión**: `coupons.id` es un UUID v7 (clave pública). El código alfanumérico se genera con
  aleatoriedad criptográfica (120 bits, alfabeto Base32 sin caracteres ambiguos, con guiones),
  se guarda cifrado con `crypt.Encrypted[string]` y se indexa su hash SHA-256 para la búsqueda.
  El contenido del QR es `CLUBMAS-1:<código>`.
- **Fundamento**: el QR no lleva datos personales (FR-039), el código no se puede predecir y un
  vuelco de la base de datos no expone códigos utilizables. Se puede volver a mostrar el código
  en "Mis cupones" porque está cifrado, no solo hasheado.
- **Alternativas**: UUID como código (largo de teclear) o código en texto plano (vulnerable si se
  filtra la base de datos).

### D-05 — Canje atómico e idempotente

- **Decisión**: el canje se ejecuta en `db.Transaction`; se bloquea la fila del cupón con
  `LockForUpdate()`, se validan todas las reglas y se actualiza con la condición
  `status = 'generado'`. Si ninguna fila cambió, se rechaza como ya utilizado. Se crea la fila
  `redemptions` con índice único en `coupon_id`. La generación de cupones bloquea la fila de la
  membresía para serializar el conteo de límites por beneficiario.
- **Fundamento**: cumple FR-043 (sin canjes duplicados, incluidos intentos simultáneos) con
  primitives verificadas del framework y sin Redis.
- **Alternativas**: cola o bloqueo distribuido (sobreingeniería para el MVP).

### D-06 — Dinero en guaraníes como enteros

- **Decisión**: todos los importes se guardan como `bigint` (int64) en guaraníes, sin decimales.
- **Fundamento**: las tarifas y precios del negocio son enteros (Gs. 10.000; Gs. 80.000); evita
  errores de redondeo y simplifica los cálculos. El guaraní se usa en la práctica sin centavos.
- **Alternativas**: `numeric.Decimal` (válido en el framework, innecesario aquí).

### D-07 — Vigencia de cupones y suscripciones calculada al leer

- **Decisión**: "vencido" de un cupón y "prueba vencida" se determinan comparando `expires_at` /
  `trial_ends_at` con la hora actual en cada consulta. Solo el cierre de períodos de facturación
  es una tarea diaria (`commands/schedule.go`, a las 00:05 en America/Asuncion).
- **Fundamento**: evita desfases entre el estado guardado y la realidad y reduce tareas
  programadas. El planificador evalúa en UTC, así que la hora local se calcula con la zona
  `America/Asuncion`.
- **Alternativas**: tareas diarias que marcan vencimientos (ventana de error entre las ejecuciones).

### D-08 — Correo transaccional con Resend y cola de base de datos

- **Decisión**: mailables con vistas propias; envío con `mail.To(...).Queue(...)` sobre el driver
  de cola `database`; `MAIL_MAILER=log` en desarrollo y pruebas, `resend` en producción.
- **Fundamento**: coincide con la constitución (Resend, sin Redis) y con reintentos ante fallos
  del proveedor.

### D-09 — Roles y permisos por contexto

- **Decisión**: tablas `roles`, `permissions`, `role_permissions` y `user_roles`; `user_roles`
  lleva `organization_id` y `merchant_id` opcionales para expresar el contexto. Un usuario es
  superadministrador por el campo `users.is_superadmin`. Las policies consultan estas tablas.
- **Fundamento**: un usuario puede tener roles distintos en varias instituciones y comercios
  (FR-014) y el aislamiento se valida en el servidor (FR-063).

### D-10 — Auditoría y notificaciones registradas

- **Decisión**: tabla `audit_logs` escrita por un helper que recibe el `ctx` de la transacción, y
  tabla `notifications` con un registro por correo enviado.
- **Fundamento**: FR-066 y trazabilidad; el framework no incluye un registro de auditoría.

### D-11 — Librerías de terceros por validar

| Necesidad | Candidato | Estado |
| --- | --- | --- |
| Generar QR en el servidor | `github.com/skip2/go-qrcode` | Por validar: comprobar módulo, licencia y mantenimiento |
| Leer QR con la cámara del operador | `@zxing/browser` o `jsqr` con `getUserMedia` | Por validar: requiere HTTPS |
| Leer archivos Excel | `github.com/xuri/excelize/v2` | Por validar |
| Componentes de interfaz | `shadcn-vue` | Por validar su integración con Vite Plus |

CSV se lee con `encoding/csv` de la biblioteca estándar (patrón mostrado en la documentación de
peticiones).

## Pruebas técnicas previas (obligatorias antes de la fase 1 de cada módulo)

1. Crear el proyecto con `laravel new` y confirmar que compila con la versión de Go instalada.
2. Sustituir React por Vue 3 + TypeScript en el andamiaje y renderizar una página Inertia.
3. Generar y canjear un cupón de prueba con dos peticiones concurrentes y comprobar un único
   canje (D-05).
4. Confirmar cifrado de columnas (`crypt.Encrypted`) y el índice por hash (D-04).
5. Confirmar el cálculo de fecha local `America/Asuncion` en la tarea programada (D-07).
6. Probar la lectura de QR con cámara sobre HTTPS.

## Limitaciones conocidas del framework a documentar en el ADR

- El framework está en beta: hay que fijar la versión y revisar cambios incompatibles al
  actualizar.
- No hay rollback de migraciones: los cambios se hacen con migraciones nuevas hacia adelante.
- El planificador trabaja en UTC.
- Un nombre de columna inexistente en una consulta provoca pánico en tiempo de ejecución: nunca
  pasar nombres de columna que vengan del usuario sin una lista permitida.
- Inertia solo funciona en rutas del grupo `web`.
