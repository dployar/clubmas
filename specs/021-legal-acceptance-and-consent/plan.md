# Implementation Plan: Legal Acceptance & Consent Evidence (D-17)

**Branch**: `021-legal-acceptance-and-consent` | **Date**: 2026-12-25 | **Spec**: [spec.md](spec.md)  
**Input**: Feature specification from `specs/021-legal-acceptance-and-consent/spec.md` (commit `df231b9`, clarificada 2026-12-25).

## Summary

Implementar un subsistema independiente dentro del monolito Laravel Go de Nonify para versionar documentos legales, presentar el contenido exacto y registrar evidencia verificable de aceptaciones contractuales y consentimientos diferenciados, con control de capacidad de representación, idempotencia, aislamiento multi-tenant, auditoría, exportación autorizada y retención conforme a política aprobada. **No se aprueban documentos legales, no se fijan reglas jurídicas definitivas no aprobadas y no se toca `feat/nonify-mcp`.**

## Technical Context

**Language/Version**: Go 1.27.5 (toolchain vigente en `go.mod`) · TypeScript estricto · Vue 3  
**Primary Dependencies**: Laravel Go `go.laravel.com v0.2.0` (`go.laravel.com/db`, `/model`, `/web`, `/auth`, `/inertia`, `/validation`), PostgreSQL (`pgx`), Inertia.js, Vue 3, Tailwind CSS, shadcn-vue  
**Storage**: PostgreSQL 18 (Neon en producción; PostgreSQL descartable en pruebas)  
**Testing**: `go test -count=1 ./...`, `go test -race`, `go vet ./...`, `gofmt`, `bun run check`, `bun run types:check`, `bun run build`, Playwright E2E; bases aisladas con documentos y usuarios ficticios  
**Target Platform**: Linux VPS (Docker Compose + Nginx + HTTPS), WSL2 para desarrollo  
**Project Type**: Monolito web B2B2C (backend Go + Inertia/Vue)  
**Performance Goals**: escritura de evento <200 ms p95 en el VPS de 1 vCPU; consulta de historial y exportación con paginación; sin impacto en emisión/canje de cupones  
**Constraints**: `approved=false` en los 9 documentos reales; ninguna credencial ni dato personal en logs; sin dependencia de MCP nativo; retención no destructiva hasta política aprobada; pruebas solo con datos ficticios  
**Scale/Scope**: MVP: 9 documentos legales versionados, decenas de miles de eventos en 12 meses, 1–3 organizaciones en piloto

## Constitution Check

| Principio | Verificación | Estado |
|---|---|---|
| I. Simplicidad y experiencia de usuario | Flujo corto, sin bloquear funcionalidades por rechazar opcionales | PASS |
| II. Arquitectura tecnológica | Laravel Go + PostgreSQL + Inertia/Vue, sin dependencias nuevas | PASS |
| III. Compatibilidad con Laravel Go | Usa `db.Transaction`, `model.Query`, `web.Request`, `auth.Session`, `tenancy.Write` ya presentes en el proyecto | PASS |
| IV. Seguridad y privacidad | Deny-by-default, autorización server-side, aislamiento por tenant, minimización (IP/UA truncados u opcionales), sin secretos en logs | PASS |
| V. Integridad de beneficios y cupones | No modifica emisión/canje; evento de aceptación no altera cupones | PASS |
| VI. Modelo comercial | No modifica precios, facturación ni D-17 como regla jurídica definitiva | PASS |
| VII. Independencia comercial | Independiente de `feat/nonify-mcp` y del lanzamiento editorial | PASS |
| VIII. Diseño y accesibilidad | Spanish, mobile-first, contraste AA, casillas no preseleccionadas, foco visible | PASS |
| IX. Calidad y pruebas | Pruebas unitarias/feature/integración/E2E con datos ficticios; cobertura de seguridad y aislamiento | PASS |
| X. Git Worktrees | Trabajo exclusivo en `.worktrees/021-legal-acceptance-and-consent` | PASS |
| XI. Spec-Driven Development | Fases specify → clarify → plan → tasks → analyze documentadas | PASS |
| XII. Infraestructura y operación | Sin servicios nuevos, sin despliegue, logs estructurados sin PII | PASS |
| XIII. Desarrollo incremental | Entregas por stories P1→P2 sin implementar ahora | PASS |

*Re-evaluación post-diseño:* sin violaciones; ninguna excepción requerida.

## Project Structure

### Documentation (this feature)

```text
specs/021-legal-acceptance-and-consent/
├── spec.md
├── plan.md              # este archivo
├── research.md          # Phase 0
├── data-model.md        # Phase 1
├── quickstart.md        # Phase 1
├── contracts/
│   └── legal-acceptance.md
└── tasks.md             # Phase 2 (/speckit.tasks)
```

### Source Code (repository root, a crear en implementación)

```text
models/
├── legal_document_version.go
└── legal_acceptance_event.go
services/
└── legalacceptance/
    ├── documents.go       # resolución de versión vigente y aprobada + SHA-256
    ├── acceptance.go      # registro idempotente, validación de capacidad
    ├── consent.go         # consentimientos independientes y retiro
    ├── export.go          # exportación autorizada por tenant + checksum
    └── retention.go       # política de conservación/anonimización configurable
handlers/
└── legal/
    ├── versions.go        # presentación del contenido exacto
    ├── acceptance.go      # endpoints de aceptación, reaceptación y retiro
    └── evidence.go        # historial y exportación
resources/js/pages/
└── Legal/
    ├── Accept.vue
    └── ConsentCenter.vue
database/migrations/
└── <fecha>_create_legal_acceptance_tables.go
tests/
├── feature/legal_acceptance_test.go
├── integration/legal_acceptance_isolation_test.go
└── e2e/legal-acceptance.spec.ts
```

## Phase 0: Research & Decisions

Ver [`research.md`](research.md). Decisiones principales: tabla de versiones con hash y clasificación `material|editorial`; tabla append-only de eventos con `supersedes_id` y `integrity_hash` (sin inmutabilidad absoluta); validación de representación reutilizando roles/tenancy existentes; IP/UA truncados y opcionales; sin reaceptación automática por cambio editorial.

## Phase 1: Design & Contracts

- [`data-model.md`](data-model.md): entidades, campos, restricciones, estados e índices.
- [`contracts/legal-acceptance.md`](contracts/legal-acceptance.md): contratos HTTP/Inertia y reglas de idempotencia/autorización.
- [`quickstart.md`](quickstart.md): preparación de datos ficticios y comandos de validación.

## Phases (ejecución futura tras aprobación)

1. **Fundamentos**: migraciones, modelos, resolvedor de versiones y hash.
2. **Aceptación contractual (P1)**: capacidad de representación, idempotencia, evidencia, auditoría.
3. **Consentimientos (P1)**: independencia, retiro, no preselección, sin bloqueo de funcionalidad.
4. **Versionado y reaceptación (P2)**: clasificación material/editorial, historial, `supersedes_id`.
5. **Exportación, retención y seguridad (P2)**: exportación autorizada con checksum, anonimización configurable, pruebas de IDOR/tenant.
6. **UX y E2E (P2)**: pantallas mobile-first accesibles, pruebas móviles y de retiro.

**No ejecutar `/speckit.implement` sin aprobación del propietario y del abogado.**
