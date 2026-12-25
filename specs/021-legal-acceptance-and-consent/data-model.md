# Data Model: Legal Acceptance & Consent Evidence

Todos los campos en UTC salvo indicación; nombres en `snake_case` según migraciones existentes. Las restricciones críticas se imponen en base de datos además de la validación de aplicación.

## Entity: LegalDocumentVersion (`legal_document_versions`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `LegalDocumentVersion.id` | bigserial | PK | Identificador interno |
| `LegalDocumentVersion.document_id` | varchar(32) | NOT NULL, patrón `^NONIFY-LEG-[0-9]{3}$` o `^DOC-TEST-[A-Z0-9-]+$` | Identificador estable del documento |
| `LegalDocumentVersion.slug` | varchar(80) | NOT NULL | Slug público o ficticio (`privacidad`, `terminos`, …) |
| `LegalDocumentVersion.version` | varchar(40) | NOT NULL | Versión textual (`0.1-borrador`, `1.0`) |
| `sha256` | char(64) | NOT NULL, hex minúsculas | SHA-256 del contenido exacto presentado |
| `LegalDocumentVersion.content_ref` | varchar(255) | NOT NULL | Ruta al archivo fuente o snapshot inmutable del contenido |
| `LegalDocumentVersion.published_at` | timestamptz | NULL | Fecha de publicación |
| `LegalDocumentVersion.effective_from` | timestamptz | NOT NULL | Inicio de vigencia |
| `LegalDocumentVersion.effective_until` | timestamptz | NULL | Fin de vigencia; NULL = vigente |
| `LegalDocumentVersion.change_classification` | varchar(16) | NOT NULL, IN (`material`,`editorial`) | Clasificación aprobada del cambio |
| `LegalDocumentVersion.approved` | boolean | NOT NULL DEFAULT false | Solo `true` tras aprobación expresa |
| `LegalDocumentVersion.approved_by` | varchar(120) | NULL | Nombre/identificador del aprobador |
| `LegalDocumentVersion.approved_at` | timestamptz | NULL | Fecha de aprobación |
| `LegalDocumentVersion.created_at` | timestamptz | NOT NULL | Auditoría |

**Unique**: `(document_id, version)`. **Índice**: `(document_id, effective_from DESC)`, `(slug, approved, effective_from)`.  
**Regla**: solo se presentan versiones con `approved=true` y `effective_from <= now < effective_until`. Los 9 documentos reales de `resources/content/legal/` permanecen `approved=false` en esta feature.

## Entity: LegalAcceptanceEvent (`legal_acceptance_events`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `LegalAcceptanceEvent.id` | bigserial | PK | Identificador del evento |
| `LegalAcceptanceEvent.event_type` | varchar(48) | NOT NULL, enum de 9 tipos | Ver `contracts/legal-acceptance.md` |
| `LegalAcceptanceEvent.document_version_id` | bigint | NOT NULL FK → `legal_document_versions.id` | Versión exacta presentada |
| `LegalAcceptanceEvent.actor_user_id` | bigint | NULL FK → `users.id` | Usuario autenticado; NULL para visitante anónimo |
| `LegalAcceptanceEvent.anonymous_ref` | varchar(64) | NULL | Referencia seudónima para visitante sin cuenta |
| `LegalAcceptanceEvent.organization_id` | bigint | NULL FK → `organizations.id` | Tenant empresa cuando corresponda |
| `LegalAcceptanceEvent.merchant_id` | bigint | NULL FK → `merchants.id` | Tenant comercio cuando corresponda |
| `LegalAcceptanceEvent.role_at_event` | varchar(40) | NULL | Rol efectivo al momento del evento |
| `LegalAcceptanceEvent.representation_capacity` | varchar(40) | NULL | Capacidad verificada (`authorized_representative`, `none`) |
| `LegalAcceptanceEvent.occurred_at` | timestamptz | NOT NULL DEFAULT now() | Timestamp UTC del evento |
| `LegalAcceptanceEvent.presented_text_ref` | varchar(255) | NOT NULL | Referencia al texto exacto presentado y su hash |
| `LegalAcceptanceEvent.acceptance_method` | varchar(40) | NOT NULL | `explicit_checkbox`, `signed_document`, `documented_email`, `withdrawal_action` |
| `LegalAcceptanceEvent.evidence_ref` | varchar(255) | NOT NULL | Referencia probatoria (ID de auditoría / documento firmado) |
| `LegalAcceptanceEvent.supersedes_id` | bigint | NULL FK → `legal_acceptance_events.id` | Evento anterior sustituido (reaceptación/retiro) |
| `LegalAcceptanceEvent.ip_truncated` | varchar(64) | NULL | IP seudonimizada/opcional según política |
| `LegalAcceptanceEvent.ua_family` | varchar(64) | NULL | Familia de navegador/opcional según política |
| `LegalAcceptanceEvent.integrity_hash` | char(64) | NOT NULL | Hash encadenado del evento y su predecesor |
| `LegalAcceptanceEvent.retention_until` | timestamptz | NULL | Fin de retención según política aprobada |
| `LegalAcceptanceEvent.anonymized_at` | timestamptz | NULL | Fecha de anonimización controlada |

**Restricciones**:
- CHECK: al menos uno de `actor_user_id` / `anonymous_ref`.
- CHECK: `ip_truncated` y `ua_family` no pueden contener IP completa ni cadena de usuario-agent sin truncar (validación en aplicación + longitud máxima).
- Unique idempotente: `(event_type, document_version_id, actor_user_id, organization_id, merchant_id)` con NULLs tratados como iguales mediante índice parcial/coalescencia para eventos de aceptación/consentimiento; retiros y reaceptaciones se vinculan por `supersedes_id`.
- **Append-only desde la aplicación**: sin UPDATE ni DELETE en handlers/servicios; solo proceso auditado de retención puede anonimizar campos personales.
- **Índices**: `(organization_id, event_type, occurred_at DESC)`, `(merchant_id, event_type, occurred_at DESC)`, `(document_version_id, occurred_at DESC)`, `(supersedes_id)`.

**Transiciones**: `aceptación inicial` → (`reaceptación` por cambio material) → … ; `consentimiento` → `retiro` ; `consentimiento` → `retiro` → `nuevo consentimiento`. Toda transición crea un nuevo evento y conserva el anterior.

## Entity: EvidenceExport (`evidence_exports`)

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| `EvidenceExport.id` | bigserial | PK | Identificador de exportación |
| `EvidenceExport.requested_by` | bigint | NOT NULL FK → `users.id` | Administrador de plataforma autorizado |
| `EvidenceExport.organization_id` | bigint | NULL | Alcance tenant empresa |
| `EvidenceExport.merchant_id` | bigint | NULL | Alcance tenant comercio |
| `EvidenceExport.filters` | jsonb | NOT NULL | Filtros aplicados (tipos, fechas, documentos) |
| `sha256` | char(64) | NOT NULL | Hash del archivo exportado |
| `EvidenceExport.row_count` | integer | NOT NULL ≥ 0 | Cantidad de eventos |
| `EvidenceExport.created_at` | timestamptz | NOT NULL | Fecha UTC |

**Regla**: toda exportación genera además un evento de auditoría `tenancy.Write` con `actor`, `scope` y `sha256`, sin incluir datos de otros tenants.

## Relaciones

- `LegalDocumentVersion 1—N LegalAcceptanceEvent`
- `User 0—N LegalAcceptanceEvent` (vía `actor_user_id`)
- `Organization 0—N LegalAcceptanceEvent` · `Merchant 0—N LegalAcceptanceEvent`
- `LegalAcceptanceEvent 0—1 LegalAcceptanceEvent` (`supersedes_id`)
