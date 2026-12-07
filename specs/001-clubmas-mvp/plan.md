# Implementation Plan: Club Más MVP

**Branch**: `main` (documentación; cada historia se implementa en su propia rama y worktree) | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-clubmas-mvp/spec.md`

## Summary

Club Más es una plataforma SaaS B2B2C paraguaya de beneficios corporativos. El MVP cubre la
landing pública, autenticación por invitación, gestión de beneficiarios y comercios, catálogo de
beneficios, generación y canje de cupones con QR, suscripciones con registro manual de pagos,
paneles, informes y correo transaccional.

Enfoque técnico: monolito modular con Laravel Go (Go 1.27+), PostgreSQL, Inertia con Vue 3,
TypeScript estricto, Tailwind y shadcn-vue. La landing se renderiza con vistas de servidor por
SEO. El canje de cupones usa transacciones con bloqueo de fila para garantizar que nunca haya
canjes duplicados. Detalle en [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27 o superior (exigido por Laravel Go); TypeScript en modo estricto; Node.js LTS

**Primary Dependencies**: Laravel Go (`go.laravel.com`, versión 0.x fijada en `go.mod`), Inertia
(adapter Vue 3), Vue 3, Tailwind CSS, shadcn-vue, Vite Plus; librerías por validar: generación de
QR (`github.com/skip2/go-qrcode`), lectura de QR en navegador, Excel (`github.com/xuri/excelize/v2`)

**Storage**: PostgreSQL (migraciones versionadas con el constructor de esquemas del framework); disco `public` local para logotipos e imágenes

**Testing**: `go test` con el cliente de pruebas del framework (`tests.New`, `RefreshDatabase`, `ActingAs`, `AssertInertia`); pruebas de concurrencia sobre canjes; `npm run check` para lint y tipos; pruebas de interfaz con el navegador disponible en el entorno

**Target Platform**: navegador móvil y de escritorio (sin aplicación nativa); servidor Linux único (VPS) con Docker Compose

**Project Type**: aplicación web full-stack (monolito modular)

**Performance Goals**: generar un cupón en menos de 30 s y validar uno en menos de 10 s (SC-001, SC-002); 500 beneficiarios y 20 canjes por minuto (SC-006)

**Constraints**: sin Redis, sin microservicios, sin API REST independiente; español, guaraníes, America/Asuncion; WCAG 2.2 AA; aislamiento institucional verificado en servidor

**Scale/Scope**: MVP para dos empresas piloto y un comercio inicial; 11 historias de usuario (US-01 a US-11), 68 requisitos funcionales

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Estado | Evidencia |
| --- | --- | --- |
| I. Simplicidad y experiencia de usuario | Cumple | Flujo principal de 8 pasos; navegación móvil de 5 entradas; sin app nativa |
| II. Arquitectura tecnológica | Cumple | Stack oficial completo; monolito modular en un repositorio; sin API REST, Redis ni microservicios; transacciones para operaciones críticas; decisiones en research.md |
| III. Compatibilidad con Laravel Go | Cumple | APIs verificadas en la documentación oficial (tabla en research.md); librerías no verificadas marcadas "por validar"; pruebas técnicas previas definidas |
| IV. Seguridad y privacidad | Cumple | Sesiones de base de datos, CSRF del grupo web, límite de intentos, autorización con policies, aislamiento por institución/comercio, QR sin datos personales, auditoría |
| V. Integridad de beneficios y cupones | Cumple | UUID + código impredecible cifrado; validación en servidor; canje atómico con `LockForUpdate` e índice único |
| VI. Modelo comercial | Cumple | Prueba de 30 días, Gs. 10.000 por membresía activa, aceptación comercial previa, registro manual de pagos |
| VII. Independencia comercial | Cumple | Prospectos fuera de datos y del sitio público (FR-068); comercios con tratamiento neutro |
| VIII. Diseño y accesibilidad | Cumple | Español, guaraníes, America/Asuncion, verde/blanco/neutros, estados de carga/error/vacío |
| IX. Calidad y pruebas | Cumple | TypeScript estricto, Go idiomático, migraciones versionadas, pruebas de autenticación, autorización, aislamiento, facturación y concurrencia |
| X. Git Worktrees | Cumple | Cada historia en rama y worktree propios bajo `.worktrees/` |
| XI. Spec-Driven Development | Cumple | Documentos spec, clarify, research, data-model, contracts, quickstart y tasks del feature `001` |
| XII. Infraestructura y operación | Cumple | VPS único, PostgreSQL privado, Docker Compose, health check `/up`, logs estructurados |
| XIII. Desarrollo incremental | Cumple | Historias independientes; importación masiva y promociones del comercio después del flujo inicial |

Sin violaciones que justificar.

**Observación resuelta**: `AGENTS.md` del repositorio mencionaba Caddy; se corrigió para que
coincida con la constitución (Nginx).

## Project Structure

### Documentation (this feature)

```text
specs/001-clubmas-mvp/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   ├── routes.md
│   ├── coupon.md
│   └── beneficiary-import.md
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

Estructura generada por `laravel new`, con los paquetes propios del dominio. El módulo Go se
llama `app`.

```text
bootstrap/app.go            # Configuración: middleware, migraciones, vistas
routes/web.go               # Todas las rutas del grupo web
handlers/                   # Controladores por área (HTTP + Inertia); sin reglas de negocio
│   ├── public/             # Landing, SEO, solicitud de demo
│   ├── auth/               # Acceso, registro, verificación, contraseña
│   ├── beneficiary/        # Portal del beneficiario
│   ├── organization/       # Portal empresarial
│   ├── merchant/           # Portal de comercios y validación de cupones
│   └── admin/              # Administración general
services/                   # Reglas de negocio independientes de la interfaz
│   ├── coupons/            # Generación y canje (transacciones)
│   ├── billing/            # Períodos, registros y pagos
│   ├── memberships/        # Invitaciones, solicitudes, importación
│   └── tenancy/            # Contexto de institución/comercio y auditoría
policies/                   # Autorización por contexto
models/                     # Un modelo por tabla
database/
│   ├── migrations/         # Versionadas, lista All
│   ├── factories/
│   └── seeders/            # Datos de demostración
mails/                      # Mailables transaccionales
jobs/                       # Trabajos en cola (base de datos)
commands/schedule.go        # Cierre diario de períodos de facturación
resources/
│   ├── js/
│   │   ├── pages/          # Páginas Inertia por área (Public no aplica: es vista de servidor)
│   │   ├── components/     # shadcn-vue y componentes propios
│   │   ├── layouts/
│   │   └── types/          # Tipos de props, sin any
│   └── views/              # Landing (vistas de servidor), correos, errores
tests/
│   ├── unit/               # Servicios y policies
│   ├── integration/        # Concurrencia de canjes, facturación, importación
│   └── feature/            # Flujos HTTP por portal, aislamiento institucional
docker/                     # Dockerfile y compose (desarrollo y producción)
Nginx se configura en docker/ como proxy inverso y terminación HTTPS
```

**Structure Decision**: se usa la estructura de aplicación web de Laravel Go (único proyecto,
monolito modular). `handlers` solo maneja HTTP; `services` contiene las reglas de negocio y las
transacciones; `policies` centraliza la autorización por contexto. La landing se sirve con vistas
de servidor y los portales con páginas Inertia en `resources/js/pages`.

## Orden de implementación (incrementos independientes)

Cada incremento = una historia de usuario, con su propia funcionalidad de Spec Kit (directorio
`specs/002-…` a `specs/012-…`, cada uno con `spec.md`, `plan.md` y `tasks.md`), una rama y un
worktree del mismo nombre dentro de `.worktrees/`. `specs/001-clubmas-mvp` es la especificación
del producto que los agrupa y mantiene los documentos compartidos (investigación, modelo de
datos, contratos, guía de validación). Las Fases 1 y 2 de `tasks.md` (andamiaje y base común) pertenecen a esta funcionalidad 001 y se
implementan en la rama `001-scaffold`; son requisito previo de todas las historias. Antes del
paso 0 debe existir un commit base en `main`, requerido por el principio X de la constitución.
Orden propuesto:

| Paso | Historia | Rama / worktree | Depende de |
| --- | --- | --- | --- |
| 0 | Andamiaje del proyecto (`laravel new`, Vue 3, Docker, Nginx, `.gitignore`, CI básico) | `001-scaffold` | commit base en `main` |
| 1 | US-08 Autenticación y cuentas | `002-autenticacion` | 0 |
| 2 | US-05 Comercios y beneficios | `003-comercios-beneficios` | 1 |
| 3 | US-04 Gestión de beneficiarios | `004-beneficiarios` | 1 |
| 4 | US-01 Explorar beneficios | `005-explorar-beneficios` | 2, 3 |
| 5 | US-02 Obtener cupón | `006-obtener-cupon` | 4 |
| 6 | US-03 Canjear cupón | `007-canjear-cupon` | 5 |
| 7 | US-06 Landing y solicitud comercial | `008-landing` | 1, 2 |
| 8 | US-07 Suscripciones y facturación | `009-suscripciones-facturacion` | 3 |
| 9 | US-09 Paneles e informes | `010-informes` | 6, 8 |
| 10 | US-10 Promociones desde el comercio | `011-promociones-comercio` | 2 |
| 11 | US-11 Importación masiva | `012-importacion-beneficiarios` | 3 |

Las pruebas técnicas 1 y 2 de `research.md` deben pasar antes de la Fase 2; las pruebas 3 a 5
antes de la historia 2 (obtener cupón); y la prueba 6 antes de la historia 3 (canjear cupón,
operador con cámara).
pruebas 3 a 5; antes del paso 7 (operador con cámara), la prueba 6.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
| --- | --- | --- |
| Ninguna | — | — |
