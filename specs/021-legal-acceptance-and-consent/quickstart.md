# Quickstart: Validación de 021-legal-acceptance-and-consent

**Estado**: plan y contratos listos; **implementación no iniciada**. Los comandos siguientes describen cómo se validará la feature cuando se autorice `/speckit.implement`.

## Prerrequisitos

- Worktree `.worktrees/021-legal-acceptance-and-consent` sobre `main` (`089c9b4`).
- Go 1.27.5, Bun, PostgreSQL 18 descartable (o Docker `postgres:18-alpine`).
- Base aislada con **documentos ficticios** `DOC-TEST-*` y usuarios/organizaciones ficticios.
- Los 9 documentos reales de `resources/content/legal/` conservan `approved=false`; no se aprueban ni se publican páginas pendientes.

## Datos ficticios de prueba

| Documento | Versión | Clasificación | Aprobado (ficticio) |
|---|---|---|---|
| `DOC-TEST-TERMS` | `0.1-fixture` | `material` | `true` solo en DB de prueba |
| `DOC-TEST-TERMS` | `0.2-fixture` | `editorial` | `true` solo en DB de prueba |
| `DOC-TEST-PRIVACY` | `0.1-fixture` | `material` | `true` solo en DB de prueba |
| `DOC-TEST-UNAPPROVED` | `0.1-fixture` | `material` | `false` |

Usuarios ficticios: representante autorizado, administrador sin capacidad de representación, colaborador de la organización A, colaborador de la organización B, visitante anónimo y superadmin de plataforma.

## Comandos de validación (futuros)

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./...
bun run check
bun run types:check
bun run build
```

## Escenarios end-to-end a comprobar

1. Aceptación inicial de `DOC-TEST-TERMS` por representante autorizado → evento con SHA-256, texto presentado, capacidad y `occurred_at` UTC.
2. Reenvío idéntico → `idempotent=true`, sin segundo evento.
3. Administrador sin capacidad → `403`, sin evento.
4. `DOC-TEST-UNAPPROVED` → `404`, sin evento.
5. Cambio editorial `0.2-fixture` → sin reaceptación obligatoria; cambio material → exige `contractual_reacceptance` con `supersedes_id`.
6. Consentimientos `specific_processing_consent`, `marketing_consent` y `cookie_consent` independientes, casillas no preseleccionadas; rechazo de marketing no bloquea el servicio.
7. Retiro `consent_withdrawal` → vinculado al evento original y cese del tratamiento.
8. Aislamiento A vs B e intento de manipulación de IDs → `404`/`403` + auditoría.
9. Exportación como superadmin con alcance de un solo tenant → `sha256` verificable y auditoría.
10. Política de retención/anonimización sobre datos ficticios → conserva hash/historial y elimina campos personales.
11. Accessibility/móvil (375/768/1024 px, foco, contraste AA, errores anunciados).

Ver [`contracts/legal-acceptance.md`](contracts/legal-acceptance.md) y [`data-model.md`](data-model.md).
