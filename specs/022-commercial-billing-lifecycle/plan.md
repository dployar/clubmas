# Implementation Plan: Commercial Billing Lifecycle

**Branch**: `022-commercial-billing-lifecycle` | **Date**: 2026-12-27 | **Spec**: [spec.md](spec.md)  
**Input**: Feature specification from `specs/022-commercial-billing-lifecycle/spec.md` (commit `c8b0736`), clarify 2026-12-27.

## Summary

Planificar la evolución del ciclo de vida comercial y de facturación de Nonify **sin implementar todavía**. El diseño parte de `services/billing` y las tablas existentes (`subscriptions`, `pricing_plans`, `billing_periods`, `billing_records`, `payments`), incorpora un modelo evaluado de plazas contratadas reutilizables y asignaciones efectivas, y separa con claridad las reglas comerciales ya aprobadas de las propuestas pendientes de aprobación del propietario, abogado y contador. Las reglas pendientes quedan parametrizadas y bloqueadas por defecto; ninguna se activa, cambia precios ni implementa SIFEN en esta fase.

## Technical Context

**Language/Version**: Go 1.27.5 (toolchain en `go.mod`) · TypeScript estricto · Vue 3  
**Primary Dependencies**: Laravel Go `go.laravel.com v0.2.0` (`db`, `model`, `web`, `inertia`, `validation`), PostgreSQL, Inertia.js, Vue 3, Tailwind CSS; sin dependencias nuevas obligatorias  
**Storage**: PostgreSQL 18 (Neon en producción; PostgreSQL descartable en pruebas); reutilizar tablas de `services/billing`  
**Testing**: `gofmt`, `go vet`, `go test -race -count=1 ./...`, `bun run check`, `bun run types:check`, `bun run build`, Playwright E2E con base aislada y datos ficticios  
**Target Platform**: Linux VPS (Docker Compose + Nginx + HTTPS); WSL2 para desarrollo  
**Project Type**: Monolito modular Laravel Go con Inertia/Vue  
**Performance Goals**: cierre de período y cálculo determinista en <300 ms p95 para pilotos de 1–3 organizaciones; exportación paginada/por rango sin bloquear la UI  
**Constraints**: importes enteros PYG; timezone `America/Asuncion`; prohibido fijar reglas pendientes; registros cerrados inmutables; sin pago automático ni SIFEN; sin modificar precios aprobados  
**Scale/Scope**: piloto inicial de 1–3 organizaciones y decenas de colaboradores por organización; diseño extensible sin microservicios

## Constitution Check

| Principio | Verificación | Estado |
|---|---|---|
| I. Simplicidad y UX | Flujos de contratación, cancelación y consulta acotados; sin estados redundantes ni prorrateo | PASS |
| II. Arquitectura tecnológica | Laravel Go + PostgreSQL + Inertia/Vue; sin servicios nuevos ni pasarela de pago | PASS |
| III. Compatibilidad Laravel Go | Usa `db`, `model`, `web`, `validation`, `date` y patrones existentes; APIs se verificarán contra la versión instalada antes de implementar | PASS |
| IV. Seguridad y privacidad | Autorización server-side, aislamiento por tenant, idempotencia, auditoría sin PII innecesaria | PASS |
| V. Integridad de beneficios y cupones | No altera emisión/canje; la suspensión por mora respetará cupones ya emitidos según regla aprobada | PASS |
| VI. Modelo comercial | Respeta precios y condiciones aprobadas; las propuestas quedan parametrizadas y bloqueadas hasta aprobación | PASS |
| VII. Independencia comercial | No introduce privilegios ni datos de comercios; facturación solo de organizaciones | PASS |
| VIII. Diseño y accesibilidad | Español, PYG, America/Asuncion, estados claros, mobile-first, WCAG 2.2 AA en UI futura | PASS |
| IX. Calidad y pruebas | Incluye pruebas de cálculo, concurrencia/idempotencia, aislamiento, snapshots y E2E | PASS |
| X. Git Worktrees | Trabajo planificado exclusivamente en `.worktrees/022-commercial-billing-lifecycle` | PASS |
| XI. Spec-Driven Development | Secuencia specify → clarify → plan → tasks → analyze documentada; implementación bloqueada | PASS |
| XII. Infraestructura y operación | Sin servicios pagos, sin cambios de despliegue ni migraciones ejecutadas | PASS |
| XIII. Desarrollo incremental | Entrega por historias P1→P2; primero reglas aprobadas, luego propuestas tras decisión | PASS |

*Re-evaluación post-diseño:* sin violaciones; las reglas pendientes no se implementan como comportamiento definitivo.

## Project Structure

### Documentation (this feature)

```text
specs/022-commercial-billing-lifecycle/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── billing-lifecycle.md
└── tasks.md
```

### Source Code (repository root, a crear solo tras aprobación)

```text
models/
├── subscription.go              # ampliar atributos de ciclo/contrato
├── billing_period.go            # tipo de período y regla aplicada
├── billing_record.go            # neto/IVA/total, snapshot y vínculo de complemento/ajuste
├── payment.go                   # estado de conciliación e idempotencia
├── billing_rule_setting.go      # configuración versionada approved|pending
├── contracted_slot.go           # plaza contratada reutilizable
├── slot_assignment.go           # asignación efectiva de colaborador a plaza
├── subscription_lifecycle_event.go
├── billing_adjustment.go
└── billing_export.go
services/
└── billing/
    ├── rules.go                 # resolución de reglas aprobadas vs pendientes
    ├── slots.go                 # plazas, asignaciones, altas/bajas/reemplazos
    ├── calendar.go              # corte día 1 / aniversario (parametrizado)
    ├── calculator.go            # extender cálculo existente con neto/IVA/total
    ├── annual.go                # contracto anual y complementario
    ├── lifecycle.go             # prueba, cancelación, mora y suspensión parametrizadas
    ├── periods.go               # cierre idempotente con snapshots
    ├── reconciliation.go        # pagos, diferencias y ajustes
    └── export.go                # exportación contable no fiscal
handlers/
├── admin/                       # cierres, conciliación, ajustes, exportación
└── organization/                # consulta de suscripción, cancelación
database/migrations/
└── <fecha>_extend_commercial_billing_lifecycle.go
resources/js/pages/
└── ...                          # pantallas de suscripción/facturación afectadas
tests/
├── unit/                        # cálculo, fechas, anual, reglas
├── feature/                     # autorización, idempotencia, cancelación
├── integration/                 # snapshots, concurrencia, aislamiento, exportación
└── e2e/                         # flujos de suscripción/facturación
```

**Structure Decision**: Extender el módulo de facturación existente sin crear un servicio separado. Los nuevas entidades viven en `models/` y la lógica en `services/billing/`, manteniendo handlers delgados y cálculos puros testeables. La implementación queda bloqueada hasta resolver las decisiones pendientes listadas en `research.md`.

## Phases

1. **Fundamentos (bloqueante)**: reglas versionadas con estado `approved|pending`, helpers de fecha/aniversario, ampliación de snapshots y contratos de auditoría.
2. **Prueba y primer período pago (P1)**: prueba exacta de 30 días, vencimiento sin conversión automática, contratación expresa e inicio de período completo.
3. **Plazas, altas, bajas y reemplazos (P1)**: modelo de plazas reutilizables y asignaciones por evento; cálculo según regla aprobada; reactivación sin doble cobro.
4. **Contratos anuales (P2)**: pago anticipado, descuento 10%, protección 12 meses y complementario; ejemplo corregido verificado.
5. **Cancelación, mora y suspensión (P2)**: solicitud programada al fin del período, conservación de acceso, eventos auditables y reglas de mora parametrizadas.
6. **Facturación, conciliación y exportación (P2)**: neto/IVA/total PYG, comprobante interno no fiscal, pagos idempotentes, ajustes y exportación verificable.
7. **UX/E2E y cierre**: estados móviles/AA, pruebas integrales y validación de quickstart.

**No ejecutar `/speckit.implement` sin aprobación expresa de las reglas pendientes.**
