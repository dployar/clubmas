# Tasks: Legal Acceptance & Consent Evidence (D-17)

**Input**: Design documents from `specs/021-legal-acceptance-and-consent/`  
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/legal-acceptance.md`  
**Tests**: requeridos explícitamente en la spec (15 casos con documentos y usuarios ficticios).  
**Estado**: plan de ejecución futura; **no implementar hasta aprobar la especificación**.

**Formato**: `[ID] [P?] [Story] Descripción (ruta exacta)`

---

## Phase 1: Setup (Shared Infrastructure)

- [ ] T001 [P] Confirmar worktree `.worktrees/021-legal-acceptance-and-consent` sobre `main` (`089c9b4`) y `approved=false` en `resources/content/legal/index.json` (FR-007, FR-020)
- [ ] T002 [P] Crear fixtures ficticios `DOC-TEST-*` y usuarios/organizaciones ficticios en base descartable según `quickstart.md` (FR-020)

---

## Phase 2: Foundational (Blocking Prerequisites)

**⚠️ CRITICAL**: ninguna story comienza hasta completar esta fase.

- [ ] T003 Crear migración `database/migrations/<fecha>_create_legal_acceptance_tables.go` con `legal_document_versions`, `legal_acceptance_events` y `evidence_exports`, restricciones CHECK, únicos idempotentes e índices de `data-model.md`: `LegalDocumentVersion.id`, `LegalDocumentVersion.document_id`, `LegalDocumentVersion.slug`, `LegalDocumentVersion.version`, `LegalDocumentVersion.sha256`, `LegalDocumentVersion.change_classification`, `LegalDocumentVersion.approved`, `LegalDocumentVersion.created_at`, `LegalDocumentVersion.presented_text`, `LegalDocumentVersion.language`, `LegalDocumentVersion.contractual_context`, `LegalDocumentVersion.source_file`, `LegalAcceptanceEvent.id`, `LegalAcceptanceEvent.event_type`, `LegalAcceptanceEvent.document_version_id`, `LegalAcceptanceEvent.actor_user_id`, `LegalAcceptanceEvent.anonymous_ref`, `LegalAcceptanceEvent.organization_id`, `LegalAcceptanceEvent.idempotency_key`, `LegalAcceptanceEvent.consent_scope`, `LegalAcceptanceEvent.presented_text_sha256`, `LegalAcceptanceEvent.merchant_id`, `LegalAcceptanceEvent.representation_capacity`, `LegalAcceptanceEvent.occurred_at`, `LegalAcceptanceEvent.integrity_hash`, `LegalAcceptanceEvent.supersedes_id`, `LegalAcceptanceEvent.retention_until`, `EvidenceExport.id`, `EvidenceExport.organization_id`, `EvidenceExport.merchant_id`, `EvidenceExport.sha256`, `EvidenceExport.download_token` (FR-004, FR-008, FR-011, FR-012, FR-013, FR-015; SC-002, SC-003, SC-007)
- [ ] T004 [P] Crear `models/legal_document_version.go` y `models/legal_acceptance_event.go` con constantes de `event_type` y `change_classification` de `data-model.md`: `LegalDocumentVersion.effective_from`, `LegalDocumentVersion.effective_until`, `LegalDocumentVersion.content_ref`, `LegalAcceptanceEvent.presented_text_sha256`, `LegalAcceptanceEvent.acceptance_method`, `LegalAcceptanceEvent.evidence_ref`, `LegalAcceptanceEvent.role_at_event`, `LegalAcceptanceEvent.ip_truncated`, `LegalAcceptanceEvent.ua_family`, `LegalAcceptanceEvent.anonymized_at`, `EvidenceExport.requested_by`, `EvidenceExport.filters`, `EvidenceExport.row_count`, `EvidenceExport.created_at` (FR-001, FR-004, FR-008, FR-009)
- [ ] T005 [P] Implementar `services/legalacceptance/documents.go`: resolución de versión aprobada y vigente, cálculo y verificación de SHA-256 del contenido presentado, rechazo de `approved=false` o fuera de vigencia, con `LegalDocumentVersion.published_at`, `LegalDocumentVersion.approved_by` y `LegalDocumentVersion.approved_at` de `data-model.md` (FR-004, FR-005, FR-007; SC-001)
- [ ] T006 [P] Implementar `services/legalacceptance/audit.go`: `integrity_hash` encadenado, `tenancy.Write` para accesos administrativos, auditoría de exportaciones y registro de anonimización; sin secretos ni PII en logs (FR-011, FR-012, FR-014, FR-015; SC-003, SC-006, SC-007)

---

## Phase 3: User Story 1 — Aceptación contractual con evidencia verificable (Priority: P1) 🎯 MVP

**Goal**: registrar aceptación contractual de representante autorizado con evidencia completa, idempotente y protegida.  
**Independent Test**: aceptar `DOC-TEST-TERMS` con representante autorizado; verificar evento y campos; reenviar sin duplicar; rechazar usuario sin capacidad y documento no aprobado.

### Tests for US1 (primero, deben fallar antes de implementar)

- [ ] T007 [P] [US1] `tests/feature/legal_acceptance_test.go`: aceptación inicial, idempotencia, representación autorizada, sin capacidad (`403`), documento `approved=false` (`404`), hash manipulado (`400`) (FR-001, FR-003, FR-007, FR-010, FR-013; SC-001, SC-002)
- [ ] T008 [P] [US1] `tests/integration/legal_acceptance_isolation_test.go`: verificación de `integrity_hash`, unicidad en DB y auditoría de aceptación (FR-011, FR-012; SC-001, SC-003)

### Implementation for US1

- [ ] T009 [US1] Implementar `services/legalacceptance/acceptance.go` con validación de capacidad de representación en el momento del evento, idempotencia por `idempotency_key`, permitiendo ciclos legítimos de consentimiento y reaceptación y persistencia transaccional de `LegalAcceptanceEvent.event_type`, `LegalAcceptanceEvent.representation_capacity`, `LegalAcceptanceEvent.occurred_at`, `LegalAcceptanceEvent.supersedes_id`, `LegalAcceptanceEvent.integrity_hash` de `data-model.md` (FR-001, FR-008, FR-010, FR-013; SC-001, SC-002)
- [ ] T010 [US1] Implementar `handlers/legal/versions.go` y `handlers/legal/acceptance.go` según `contracts/legal-acceptance.md` (`GET /legal/documents/{document_id}/current`, `POST /legal/acceptances`), con autorización server-side y respuestas sin PII (FR-005, FR-007, FR-011; SC-001)
- [ ] T011 [US1] Registrar rutas en `routes/web.go` bajo sesión y middleware de tenancy existentes, sin exponer evidencia en el apex público (FR-011, FR-020)

**Checkpoint**: US1 funcional y verificable de forma independiente con datos ficticios.

---

## Phase 4: User Story 2 — Consentimientos separados y retiro (Priority: P1)

**Goal**: consentimientos independientes, no preseleccionados, con retiro y sin bloqueo de funcionalidad esencial.  
**Independent Test**: presentar bloques separados, aceptar solo uno, retirarlo, comprobar eventos vinculados y que rechazar marketing no bloquea el servicio.

### Tests for US2

- [ ] T012 [P] [US2] `tests/feature/legal_consent_test.go`: independencia de finalidades, casillas no preseleccionadas, retiro de consentimiento, rechazo de marketing sin bloqueo, no exigencia de consentimiento cuando la política de base jurídica lo excluye (FR-002, FR-003, FR-017, FR-018, FR-019; SC-004)
- [ ] T013 [P] [US2] `tests/e2e/legal-acceptance.spec.ts`: flujo móvil/accessibility de aceptación y retiro a 375/768/1024 px (FR-016, FR-017, FR-018; SC-004)

### Implementation for US2

- [ ] T014 [US2] Implementar `services/legalacceptance/consent.go` con motor parametrizable de base jurídica (sin codificar obligaciones no aprobadas), retiro idempotente y vinculación por `LegalAcceptanceEvent.supersedes_id` y `LegalAcceptanceEvent.event_type` de `data-model.md` (FR-001, FR-002, FR-003, FR-013)
- [ ] T015 [US2] Implementar `POST /legal/consents/{event_id}/withdraw` en `handlers/legal/acceptance.go` con validación de titularidad y auditoría (FR-011, FR-018)
- [ ] T016 [US2] Crear `resources/js/pages/Legal/ConsentCenter.vue`: casillas no preseleccionadas, una por finalidad, enlace al documento completo, historial de versiones aceptadas y retiro; mobile-first y accesible (FR-016, FR-017, FR-018, FR-019)

**Checkpoint**: US1 + US2 funcionales e independientes.

---

## Phase 5: User Story 3 — Versionado, cambios materiales y reaceptación (Priority: P2)

**Goal**: distinguir cambios materiales de editoriales y exigir reaceptación solo cuando corresponda.  
**Independent Test**: publicar corrección editorial (sin reaceptación) y cambio material (con reaceptación y `supersedes_id`).

### Tests for US3

- [ ] T017 [P] [US3] `tests/feature/legal_versioning_test.go`: corrección editorial sin reaceptación, cambio material con `409` y reaceptación vinculada, documento no vigente, historial de versiones (FR-006, FR-007, FR-018; SC-005)

### Implementation for US3

- [ ] T018 [US3] Extender `services/legalacceptance/documents.go` y `services/legalacceptance/acceptance.go` para evaluar `LegalDocumentVersion.change_classification`, `LegalDocumentVersion.effective_from`, `LegalDocumentVersion.effective_until` y `LegalAcceptanceEvent.supersedes_id` de `data-model.md` (FR-006, FR-007; SC-005)
- [ ] T019 [US3] Implementar historial en `handlers/legal/evidence.go` (`GET /legal/acceptances/history`) paginado y aislado por tenant (FR-011, FR-018)

---

## Phase 6: User Story 4 — Consulta, exportación y conservación autorizada (Priority: P2)

**Goal**: exportar evidencia de un solo tenant con checksum y aplicar retención sin inmutabilidad absoluta.  
**Independent Test**: exportar tenant A verificando ausencia de B y checksum; aplicar anonimización sobre datos ficticios conservando hash e historial.

### Tests for US4

- [ ] T020 [P] [US4] `tests/integration/legal_acceptance_isolation_test.go`: IDOR entre empresas y comercios, manipulación de identificadores, exportación autorizada con checksum y auditoría (FR-011, FR-013, FR-014; SC-003, SC-006)
- [ ] T021 [P] [US4] `tests/integration/legal_retention_test.go`: anonimización controlada conservando `LegalAcceptanceEvent.integrity_hash`, `LegalAcceptanceEvent.occurred_at` y `LegalAcceptanceEvent.retention_until` de `data-model.md` (FR-012, FR-015; SC-007)

### Implementation for US4

- [ ] T022 [US4] Implementar `services/legalacceptance/export.go`, `POST /legal/acceptances/export` y `GET /legal/acceptances/exports/{id}/download`: alcance obligatorio por tenant, `EvidenceExport.sha256`, `EvidenceExport.row_count`, `EvidenceExport.filters` y `EvidenceExport.requested_by` de `data-model.md`, con auditoría (FR-011, FR-014; SC-006)
- [ ] T023 [US4] Implementar `services/legalacceptance/retention.go`: política configurable de conservación/anonimización sin eliminación automática hasta aprobación, registrando `LegalAcceptanceEvent.anonymized_at` de `data-model.md` (FR-012, FR-015; SC-007)
- [ ] T024 [US4] Crear `resources/js/pages/Legal/Accept.vue`: vista del documento exacto, versión, hash y constancia descargable, accesible y mobile-first (FR-016, FR-018)

---

## Phase 7: Polish & Cross-Cutting

- [ ] T025 [P] Verificar que `resources/content/legal/index.json` conserva `approved=false` en los 9 documentos reales y que ninguna prueba usa datos reales (FR-007, FR-020)
- [ ] T026 [P] Ejecutar `quickstart.md` completo: `gofmt`, `go vet`, `go test -count=1 ./...`, `go test -race`, `go build`, `bun run check`, `bun run types:check`, `bun run build` (SC-001…SC-007)
- [ ] T027 [P] Revisar dependencias y aislamiento respecto de `feat/nonify-mcp` y del lanzamiento editorial (FR-020)

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (bloqueante) → US1 (P1, MVP) → US2 (P1) → US3/US4 (P2) → Polish.
- US1 y US2 pueden implementarse en paralelo tras Phase 2 si hay capacidad; US3 y US4 dependen de la definición de eventos de US1.
- No hay dependencia de `feat/nonify-mcp`, ni de publicación legal o captación comercial.

## Coverage Summary

- FR-001…FR-020: cubiertos por T003–T027.
- SC-001…SC-007: cubiertos por T005–T026.
- US1–US4: cada una con tests propios y checkpoint independiente.
- Entidades y campos de `data-model.md`: citados explícitamente en tareas implementadoras T003, T004, T005, T006, T009, T014, T018, T022, T021, T023.
