# Contracts: Legal Acceptance & Consent Evidence

Prefijo propuesto: `/legal/` en el host de aplicación (`app.nonify.app`), protegido por sesión y autorización server-side; sin exponer evidencia en el apex público. Todos los payloads en español para la UI, claves `snake_case`.

## Tipos de evento (`event_type`)

| Valor | Finalidad | Actor | ¿Exige capacidad de representación? |
|---|---|---|---|
| `contractual_terms` | Aceptación de términos | Representante empresa / comercio | Sí |
| `subscription_contract_acceptance` | Aceptación de contrato de suscripción | Representante autorizado de empresa | Sí |
| `merchant_agreement_acceptance` | Aceptación de acuerdo de comercios | Representante de comercio | Sí |
| `privacy_notice_acknowledgement` | Constancia de presentación del aviso de privacidad | Colaborador / visitante | No |
| `specific_processing_consent` | Consentimiento para tratamiento específico cuando sea base jurídica | Persona afectada | No |
| `marketing_consent` | Consentimiento de marketing (opcional) | Persona afectada | No |
| `cookie_consent` | Consentimiento de cookies (opcional) | Visitante / usuario | No |
| `consent_withdrawal` | Retiro de consentimiento previo | Persona afectada | No |
| `contractual_reacceptance` | Reaceptación por cambio material | Representante autorizado | Sí |

No se enviará un único flag «acepto» para varias finalidades.

## GET `/legal/documents/{document_id}/current`

Devuelve versión aprobada y vigente: `document_id`, `version`, `sha256`, `presented_text`, `published_at`, `effective_from`, `change_classification`, `approval_state`.  
**Errores**: `404` si `approved=false`, fuera de vigencia o inexistente. Ningún documento real se aprueba en esta feature.

## POST `/legal/acceptances`

**Request**: `document_id`, `version`, `sha256`, `event_type`, `acceptance_method`, `organization_id` o `merchant_id` cuando corresponda, `representation_capacity` (para tipos contractuales), `presented_text_digest` (confirmación del contenido mostrado), `consent_scope` (para `specific_processing_consent`).  
**Validaciones server-side**:
1. Versión existe, `approved=true`, vigente y `sha256` coincide con la presentada.
2. `event_type` compatible con el documento y con el rol del actor.
3. Capacidad de representación verificada en el momento del evento para tipos contractuales.
4. Para consentimientos: el motor de base jurídica configurado determina si se requiere; **no se exige consentimiento de privacidad de forma indiscriminada**.
5. Idempotencia: si ya existe evento igual para `(event_type, document_version_id, actor, tenant)`, devuelve `200` con el evento existente y `idempotent=true`, sin crear duplicado.

**Response `201`**: `event_id`, `occurred_at`, `document_id`, `version`, `sha256`, `event_type`, `integrity_hash`, `evidence_ref`.  
**Errores**: `400` hash/versión manipulados o documento no vigente; `403` sin capacidad o sin pertenencia al tenant; `409` conflicto de versión material que exige reaceptación; `422` validación.

## POST `/legal/consents/{event_id}/withdraw`

**Request**: `reason` opcional.  
**Validaciones**: solo el titular del consentimiento o administrador autorizado del tenant correspondiente; el evento original debe ser un consentimiento activo; retiro idempotente si ya existe retiro vigente.  
**Response `201`**: nuevo evento `consent_withdrawal` con `supersedes_id = event_id`; el sistema deja de tratar la finalidad retirada conforme a la política aprobada. **No bloquea** funcionalidades esenciales ni marketing rechazado.

## GET `/legal/acceptances/history`

Devuelve historial paginado del tenant/autor autorizado: `event_id`, `event_type`, `document_id`, `version`, `sha256`, `occurred_at`, `supersedes_id`, `state`. Aislamiento estricto: un usuario de la organización A no puede consultar eventos de la organización B ni de comercios; manipulación de IDs → `404`/`403` y auditoría.

## GET `/legal/acceptances/export`

Solo administrador de plataforma. **Query**: `organization_id` o `merchant_id` obligatorio, `from`, `to`, `document_id`, `event_type`.  
**Response**: archivo JSON/CSV con `sha256` del contenido, `row_count`, rango aplicado; crea `evidence_exports` y auditoría `tenancy.Write`. Sin datos de otros tenants; campos personales mínimos y sujetos a retención.

## Política de retención (configurable, no implementada aún)

- `retention_until` calculado por política aprobada (D-11); hasta entonces **no se ejecuta eliminación automática**.
- Anonimización controlada: conserva documento, versión, hash, tipo, timestamp y `integrity_hash`; elimina o seudonimiza `actor_user_id`, `anonymous_ref`, `ip_truncated`, `ua_family`.
- Sin inmutabilidad absoluta que impida cumplir obligaciones de supresión.
