# Research: Legal Acceptance & Consent Evidence

## Decision 1 — Versionado inmutable de documentos legales

- **Decision**: tabla `legal_document_versions` con `document_id` estable (NONIFY-LEG-00x), `version`, `presented_text` (snapshot exacto e inmutable en la propia fila), `language`, `contractual_context`, `sha256` calculado sobre `presented_text` y verificado al recuperar, `source_file` solo informativo, `published_at`, `effective_from`, `effective_until`, `change_classification` (`material` | `editorial`) y `approved` / `approved_by` / `approved_at` espejados de `resources/content/legal/index.json`.
- **Rationale**: permite reconstruir exactamente qué texto se presentó sin duplicar HTML en cada evento; `approved=false` en los documentos reales se conserva y la feature no modifica el índice legal.
- **Alternatives considered**: (a) guardar HTML completo en cada evento (duplicación); (b) una referencia a archivo mutable sin snapshot ni hash (no verificable, rechazado). Descartadas.

## Decision 2 — Eventos append-only con protección compatible con eliminación

- **Decision**: `legal_acceptance_events` solo INSERT/SELECT desde la aplicación, `integrity_hash` encadenado por `(tenant, documento, evento anterior)` y exportación verificable por checksum. La protección contra alteraciones se logra con restricciones de base de datos, hash encadenado y auditoría, **sin inmutabilidad absoluta** que impida la anonimización/eliminación legal. La eliminación/anonimización se realiza mediante un proceso administrativo controlado y auditado conforme a la política aprobada, registrando el borrado en una tabla de control sin contenido personal.
- **Rationale**: protege contra alteración sin crear una inmutabilidad absoluta incompatible con obligaciones de supresión de la Ley 7593/2025.
- **Alternatives considered**: (a) inmutabilidad absoluta (incompatible con D-11); (b) UPDATE libre (sin valor probatorio). Descartadas.

## Decision 3 — Capacidad de representación

- **Decision**: reutilizar roles y memberships existentes (`models.User`, `services/tenancy`), exigiendo un flag/permiso explícito de representación para `contractual_terms`, `subscription_contract_acceptance` y `merchant_agreement_acceptance`; revalidar en el momento del evento, no al abrir la pantalla.
- **Rationale**: evita que un administrador empresarial sin delegación firme el contrato B2B; mantiene autorización server-side.
- **Alternatives considered**: (a) cualquier administrador de la organización (riesgo jurídico); (b) firma externa de terceros (fuera del MVP). Descartadas.

## Decision 4 — Consentimientos independientes y base jurídica

- **Decision**: `privacy_notice_acknowledgement`, `specific_processing_consent`, `marketing_consent` y `cookie_consent` son eventos separados; el motor consulta una política configurable (aprobada por el abogado) que determina si un tratamiento requiere consentimiento o se apoya en otra base jurídica. No se exige consentimiento de privacidad de forma indiscriminada.
- **Rationale**: una casilla genérica no prueba finalidades distintas y puede ser abusiva; la parametrización evita codificar reglas jurídicas no aprobadas.
- **Alternatives considered**: (a) casilla única «acepto todo» (rechazado por D-17); (b) hardcodear obligaciones legales definitivas (rechazado por el propietario). Descartadas.

## Decision 5 — Cambio material vs corrección editorial

- **Decision**: `change_classification` es un campo aprobado explícitamente al publicar una versión; solo `material` genera exigencia de reaceptación para aceptaciones previas vigentes. Un cambio de SHA-256 sin clasificación material **no** dispara reaceptación automática.
- **Rationale**: evita fricción innecesaria por correcciones tipográficas y mantiene trazabilidad completa de todas las versiones.
- **Alternatives considered**: (a) reaceptar por cualquier cambio de hash (rechazado explícitamente); (b) no versionar correcciones (pierde exactitud probatoria). Descartadas.

## Decision 6 — Minimización de IP y User Agent

- **Decision**: IP y User Agent **opcionales**; si se habilitan por política aprobada, se almacenan truncados/seudonimizados (p. ej., `/24` IPv4, `/64` IPv6, familia de navegador) y se eliminan al vencer la retención activa.
- **Rationale**: proporcionalidad y minimización de datos personales; la evidencia principal es documento + versión + hash + actor + capacidad + timestamp.
- **Alternatives considered**: almacenar IP/UA completos de forma permanente (desproporcionado). Descartado.

## Decision 7 — Idempotencia y unicidad

- **Decision**: clave única lógica `(event_type, document_version_id, actor_key, organization_id)` para eventos de aceptación/consentimiento; retiros y reaceptaciones permiten múltiples eventos encadenados por `supersedes_id`, pero un retiro del mismo consentimiento activo es idempotente.
- **Rationale**: doble clic o reintento de red no duplica evidencia; el historial de cambios permanece completo.
- **Alternatives considered**: deduplicación solo en frontend (insuficiente). Descartada.

## Decision 8 — Pruebas

- **Decision**: toda prueba usa documentos ficticios (`DOC-TEST-*`), organizaciones y usuarios ficticios creados en base PostgreSQL descartable; los 9 documentos reales permanecen `approved=false` y no se publican páginas pendientes.
- **Rationale**: evitar aprobaciones o evidencia sobre documentos reales no aprobados.
