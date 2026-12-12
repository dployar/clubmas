# Implementation Plan: Piloto corporativo en Paraguay

**Branch**: `013-piloto-corporativo-paraguay` | **Date**: 2026-12-12 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/013-piloto-corporativo-paraguay/spec.md`

## Summary

Completar el ciclo comercial del piloto: acceso y canje desde los portales, prueba de 30 días
iniciada por el administrador, aceptación comercial que fija tarifa y primer período pago,
cierre de períodos con desglose por programa, registro manual de transferencias y bloqueo del
catálogo/emisión cuando vence la prueba sin aceptación. Se apoya en los módulos existentes de
autenticación, catálogo, cupones, suscripciones y facturación de Laravel Go.

## Technical Context

**Language/Version**: Go 1.27 para backend; TypeScript en modo estricto, Vue 3 e Inertia.js para frontend.

**Primary Dependencies**: Laravel Go v0.2.0 (auth, model, db, schema, validation, inertia, mail), Tailwind CSS 4, Vite, PostgreSQL driver. Sin dependencias nuevas previstas.

**Storage**: PostgreSQL (migraciones versionadas en `database/migrations/`).

**Testing**: `go test ./...` con `laraveltest`/`webtest` (feature, integration, performance, unit); `npm run types:check`; `npm run build`; verificación responsive con Playwright sobre el servidor de desarrollo.

**Target Platform**: VPS Linux con Docker Compose y Nginx; navegadores modernos, interfaz mobile-first.

**Project Type**: aplicación web monolítica modular (backend Laravel Go + frontend Inertia/Vue en un solo repositorio).

**Performance Goals**: páginas de portal por debajo de 1 s en el VPS del MVP; cierre de períodos acotado por empresa y período, sin recorrer el padrón completo de la plataforma.

**Constraints**: un solo VPS en el MVP; sin Redis ni pasarela de pago; cobro por transferencia registrado manualmente; moneda Gs.; zona horaria America/Asuncion; sin prorrateo; no crear cuentas demo en producción.

**Scale/Scope**: piloto con pocas empresas, hasta ~100 empleados habilitados por empresa y una red de comercios concentrada en una zona; 6 pantallas de administración y los portales de empresa, comercio y beneficiario.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Gate | Cumplimiento |
|-----------|------|--------------|
| I. Simplicidad y UX | Flujo acceder → explorar → generar cupón → usar, mobile-first | El plan conserva el flujo existente y agrega solo reglas de acceso y cobro. PASS |
| II. Arquitectura | Laravel Go nativo, monolito modular, PostgreSQL, sin Redis ni microservicios | Solo se usan servicios, modelos, migraciones y middlewares nativos. PASS |
| III. Compatibilidad | Verificar APIs contra la versión instalada | Se consulta la documentación de Laravel Go v0.2.0 antes de tocar APIs. PASS |
| IV. Seguridad | Autorización server-side, aislamiento, mínimo privilegio, auditoría | El bloqueo por suscripción y el menú por rol se validan en el servidor; se mantienen auditorías. PASS |
| V. Cupones | Canje atómico e idempotente, QR sin datos personales | No se modifica la generación del QR ni la transacción de canje; se agregan pruebas de regresión. PASS |
| VI. Modelo comercial | Prueba 30 días, Gs. 10.000/miembro, tarifas por empresa/programa, no activar sin aceptación, trazabilidad | Es el núcleo de la spec y del plan. PASS |
| VII. Independencia comercial | Trato neutral a comercios | No se agregan privilegios por comercio. PASS |
| VIII. Diseño | Español, Gs., America/Asuncion, mockup, accesibilidad, estados | Se usan el sistema de diseño y los layouts existentes; se verifican 375/768/1023/1024 px. PASS |
| IX. Calidad | Migraciones versionadas, pruebas unitarias/integración/e2e, concurrencia | El plan incluye pruebas de cada escenario, incluidos reintentos y concurrencia. PASS |
| X. Worktrees | Desarrollo en `.worktrees/` | Rama y worktree `013-piloto-corporativo-paraguay` ya creados. PASS |
| XI. Spec-Driven | Spec antes del plan | `spec.md` clarificado existe en la misma rama. PASS |
| XII. Infraestructura | VPS único, PostgreSQL privado, Compose, Nginx, health, backups | No se cambia la infraestructura del MVP. PASS |
| XIII. Incremental | MVP funcional, incrementos independientes | Cada historia P1 puede verificarse por separado aunque comparten servicios. PASS |

No hay violaciones que justificar.

**Re-evaluación post-diseño**: los artefactos de Fase 1 (modelo de datos, contratos y
quickstart) mantienen los mismos gates en PASS; no introducen dependencias, servicios ni
permisos nuevos fuera de los principios de la constitución.

## Project Structure

### Documentation (this feature)

```text
specs/013-piloto-corporativo-paraguay/
├── plan.md              # Este archivo
├── research.md          # Fase 0: decisiones técnicas
├── data-model.md        # Fase 1: entidades y migraciones
├── quickstart.md        # Fase 1: guía de validación
├── contracts/
│   └── routes.md        # Fase 1: rutas y payloads afectados
├── checklists/
│   └── requirements.md
└── spec.md
```

### Source Code (repository root)

```text
handlers/
├── admin/               # subscriptions.go, billing.go, site_settings.go, ...
├── beneficiary/         # coupons.go, benefits.go, home.go, favorites.go
├── merchant/            # coupons.go, dashboard.go, ...
└── organization/        # subscription.go, dashboard.go, members.go, ...

middleware/              # membership.go, merchant.go, admin.go, redirect.go
models/                  # subscription, billing_period, billing_record, payment,
                         # pricing_plan, organization_membership, coupon, benefit_program
services/
├── billing/             # subscriptions.go, periods.go
├── coupons/             # issue.go, redeem.go, validate.go
├── memberships/         # service.go, import_commit.go
└── tenancy/             # context.go, dashboard.go

database/
├── migrations/          # nuevas migraciones versionadas
└── seeders/             # demo_seeder.go, seeders.go

routes/web.go            # rutas web de los portales
resources/js/pages/      # Admin/, Organization/, Merchant/, Beneficiary/
tests/feature/           # pruebas de aceptación del piloto
```

**Structure Decision**: monolito modular de un solo proyecto. Las reglas de negocio viven en
`services/`, la autorización en `middleware/` y `policies/`, la persistencia en `models/` con
migraciones versionadas, y las pantallas en `resources/js/pages/` con Inertia.

## Complexity Tracking

No hay violaciones a la constitución. No se agrega complejidad injustificada: se reutilizan
los módulos existentes de suscripción, facturación, cupones y tenencia.
