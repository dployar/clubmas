# Feature Specification: Legal Acceptance & Consent Evidence (D-17)

**Feature Branch**: `021-legal-acceptance-and-consent`  
**Created**: 2026-12-25  
**Status**: Draft — pendiente de revisión del propietario y del abogado  
**Input**: D-17 de `docs/commercial-launch/legal-decisions-18.md` (PR #15, `089c9b4`); resoluciones de las 18 decisiones legales y de los 9 documentos en `resources/content/legal/`.

> Esta especificación **no aprueba documentos legales**, **no implementa funcionalidad**, **no activa captación comercial** y es independiente del MCP nativo (`feat/nonify-mcp`) y del lanzamiento editorial. No reemplaza el dictamen de un abogado habilitado en Paraguay ni la decisión del propietario.

## Clarifications

### Session 2026-12-25

- Q: ¿Debe exigirse consentimiento de privacidad a todos los usuarios para cualquier tratamiento? → A: No; solo cuando sea la base jurídica aplicable validada por el abogado, conservando la constancia de presentación del aviso separada.
- Q: ¿Puede la implementación anticipar obligaciones jurídicas aún no aprobadas como reglas definitivas? → A: No; se implementan mecanismos genéricos parametrizables y las reglas definitivas quedan pendientes de aprobación del propietario y del abogado.
- Q: ¿Qué estado deben tener los documentos legales reales durante las pruebas? → A: `approved=false`; todas las pruebas usan documentos y usuarios ficticios en bases aisladas.
- Q: ¿La feature depende del MCP nativo o del lanzamiento editorial? → A: No; es independiente de `feat/nonify-mcp` y de la publicación de páginas pendientes.

## Alcance y objetivo

Registrar evidencia verificable, mínima y protegida de las aceptaciones contractuales y de los consentimientos de los usuarios de Nonify, de modo que sea posible demostrar **qué texto exacto, en qué versión, quién y cuándo** aceptó o consintió, y permitir su retiro o reaceptación conforme a derecho.

No se exigirá consentimiento cuando exista otra base jurídica aplicable debidamente validada por el abogado (por ejemplo, ejecución de contrato u obligación legal). Aceptación de términos y consentimiento de privacidad **son registros distintos** y nunca se sustituyen entre sí.

## Actores

1. **Representante autorizado de empresa** — acepta términos y contrato de suscripción en nombre de la organización; su capacidad de representación debe verificarse.
2. **Administrador empresarial** — gestiona el programa y puede presentar avisos o iniciar flujos de aceptación dentro de su organización; no representa automáticamente a la empresa ante el contrato salvo delegación expresa.
3. **Representante de comercio aliado** — acepta el acuerdo de afiliación de comercios.
4. **Colaborador** — recibe constancia del aviso de privacidad y otorga, si corresponde, consentimientos específicos; no acepta el contrato B2B.
5. **Administrador de plataforma** — consulta y exporta evidencia bajo control de acceso y con auditoría; no puede alterar registros.
6. **Visitante anónimo cuando corresponda** — consentimiento de cookies y, si aplica, constancia de presentación del aviso; sin datos personales innecesarios.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Aceptación contractual con evidencia verificable (Priority: P1)

El representante autorizado de una empresa (o de un comercio) revise el documento legal vigente y apruebado, manifieste su aceptación y el sistema registre el texto exacto presentado junto con la versión, el hash y la capacidad de representación.

**Why this priority**: sin prueba de aceptación es difícil oponer los términos y el contrato al cliente (brecha D-17); bloquea contratos pagos.

**Independent Test**: con un documento aprobado y vigente, un representante autorizado acepta; se consulta el registro generado y se verifica que reproduce documento, versión, SHA-256, texto presentado, actor, capacidad, organización y timestamp UTC, sin posibilidad de edición desde la aplicación.

**Acceptance Scenarios**:

1. **Given** un documento aprobado y vigente y un representante con capacidad verificada, **When** acepta explícitamente, **Then** se crea un único evento de aceptación con todos los campos mínimos y se le muestra constancia verificable.
2. **Given** el mismo usuario reenvía la solicitud de aceptación dos veces (doble clic o reintento de red), **When** se procesan ambas, **Then** se registra un solo evento por idempotencia.
3. **Given** un usuario sin rol ni capacidad de representación, **When** intenta aceptar en nombre de la organización, **Then** el sistema rechaza la acción con 403/422 y no crea evidencia.
4. **Given** un documento con `approved=false` o fuera de vigencia, **When** se intenta registrar aceptación, **Then** se rechaza y no se muestra como aceptable.

### User Story 2 — Consentimientos separados y retiro (Priority: P1)

El colaborador o visitante reciba el aviso de privacidad y otorgue o retire, de forma independiente y no preseleccionada, los consentimientos que correspondan (tratamientos específicos cuando sean la base jurídica, marketing y cookies), sin perder funcionalidad esencial por rechazar opcionales.

**Why this priority**: evita una aceptación genérica inválida para varias finalidades y respeta la Ley 7593/2025 y derechos de retiro.

**Independent Test**: presentar los tres bloques diferenciados, aceptar solo uno, retirarlo después y comprobar que cada evento queda registrado por separado y que el rechazo de marketing no bloquea el uso del servicio.

**Acceptance Scenarios**:

1. **Given** un visitante o colaborador, **When** abre el panel de consentimientos, **Then** ninguna casilla opcional está preseleccionada y cada finalidad tiene enlace al texto completo y estado independiente.
2. **Given** rechazo de marketing, **When** continúa navegando o usando el programa, **Then** no se bloquea ninguna funcionalidad esencial ni se registran eventos de consentimiento de marketing.
3. **Given** un consentimiento previamente otorgado, **When** lo retira, **Then** se registra un evento de retiro vinculado al consentimiento original y se detiene el tratamiento correspondiente según la política aprobada.
4. **Given** un tratamiento basado en obligación legal o ejecución de contrato debidamente validada, **When** se evalúa el flujo, **Then** no se exige casilla de consentimiento para ese tratamiento.

### User Story 3 — Versionado, cambios materiales y reaceptación (Priority: P2)

La plataforma distinga cambios materiales de correcciones editoriales y exija reaceptación solo cuando el cambio sea material y afecte al documento previamente aceptado.

**Why this priority**: evitar reaceptaciones innecesarias por cada cambio de hash y, a la vez, garantizar que un cambio sustantivo no quede cubierto por una aceptación antigua.

**Independent Test**: publicar una corrección ortográfica (sin reaceptación) y después un cambio material de clauses (con reaceptación bloqueante para el flujo contractual), verificando el historial de versiones aceptadas.

**Acceptance Scenarios**:

1. **Given** una corrección editorial clasificada como tal, **When** se publica una nueva versión, **Then** la aceptación previa sigue vigente y se conserva el registro de la versión nueva.
2. **Given** un cambio material en términos o contrato, **When** el usuario inicia una acción contractual posterior, **Then** debe reaceptar la nueva versión y se registra un evento de reaceptación vinculado al anterior (`supersedes_id`).
3. **Given** un documento no vigente, **When** se consulta el historial, **Then** se muestran versión, fecha de publicación, vigencia y clasificación del cambio.

### User Story 4 — Consulta, exportación y conservación autorizada (Priority: P2)

El administrador de plataforma consulte y exporte evidencia de una organización o comercio con trazabilidad, dentro de los límites de retención aprobados y sin exponer datos de otros tenants.

**Why this priority**: necesaria para defender la empresa ante reclamos y para atender derechos de acceso/supresión.

**Independent Test**: exportar evidencia de la organización A y verificar que no contiene registros de la organización B, que la exportación queda auditada y que la política de retención/eliminación se aplica sin romper obligaciones de conservación.

**Acceptance Scenarios**:

1. **Given** un administrador de plataforma autorizado, **When** exporta evidencia de una organización, **Then** recibe documentos, versiones, hashes, tipos, timestamps y referencias probatorias de ese tenant únicamente, y la exportación queda registrada en auditoría.
2. **Given** un usuario de la organización A, **When** intenta consultar o exportar evidencia de la organización B manipulando identificadores, **Then** recibe 404/403 y no obtiene datos.
3. **Given** vencido el plazo de conservación aprobado, **When** se aplica la política de eliminación o anonimización, **Then** los datos personales se eliminan o seudonimizan de forma trazable sin violar obligaciones legales de conservación.

## Edge Cases

- Solicitud de aceptación con `document_id`, `version` o `sha256` manipulados o no coincidentes con el documento publicado.
- Aceptación simultánea de dos representantes autorizados de la misma organización (idempotencia y resolución de conflicto).
- Cambio de rol del usuario entre la presentación del documento y el envío de la aceptación (revalidar capacidad en el momento del evento).
- Documento aprobado pero con fecha de vigencia futura o ya finalizada.
- Retiro de consentimiento después de la eliminación de la cuenta o de la baja de la organización.
- Exportación solicitada durante una ventana de eliminación programada.
- Fallo de red entre la presentación del texto y la persistencia del evento (no registrar aceptación sin evidencia de presentación).
- Intentos de modificar o borrar eventos mediante acceso directo a la API o a la base.
- Pérdida o re-cifrado de respaldos: la evidencia exportada debe poder verificarse por hash sin depender de registros vivos.

## Requirements *(mandatory)*

### Functional Requirements

**Tipos de registro (mutuamente excluyentes y nunca genéricos)**

- **FR-001**: El sistema MUST diferenciar: `contractual_terms`, `subscription_contract_acceptance`, `merchant_agreement_acceptance`, `privacy_notice_acknowledgement`, `specific_processing_consent`, `marketing_consent`, `cookie_consent`, `consent_withdrawal` y `contractual_reacceptance`.
- **FR-002**: El sistema MUST NO usar un único registro genérico «acepto» para satisfacer varias finalidades, ni exigir consentimiento donde el abogado haya validado otra base jurídica aplicable.
- **FR-003**: La constancia de presentación del aviso de privacidad MUST distinguirse del consentimiento para tratamientos específicos y de la aceptación de términos.

**Versionado y metadatos del documento**

- **FR-004**: Cada versión documental MUST registrar `document_id` estable (NONIFY-LEG-00x), `version`, `sha256` del contenido exacto presentado, fecha de publicación, fecha de vigencia, `change_classification` (`material` | `editorial`), estado de aprobación (`approved`, `approved_by`, `approved_at`) y referencia al archivo fuente.
- **FR-005**: El sistema MUST conservar un snapshot versionado e inmutable del contenido exacto (`presented_text`, idioma, contexto contractual, vigencia, versión) y calcular/verificar su SHA-256 al presentar y al recuperar; una referencia a contenido mutable no es suficiente.
- **FR-006**: El sistema MUST NO exigir reaceptación automática por cualquier cambio de hash; la reaceptación MUST depender de `change_classification = material` y de las reglas aprobadas por el abogado.
- **FR-007**: Solo se pueden presentar para aceptación documentos con `approved=true` y dentro de su ventana de vigencia.

**Evidencia mínima**

- **FR-008**: Cada evento MUST registrar como mínimo: identificador deusuario o aplicable, `organization_id` o `merchant_id` cuando corresponda, `role` efectivo, `representation_capacity` cuando aplique, `occurred_at` en UTC, `document_id`, `version`, `sha256`, `event_type`, `presented_text` (o referencia íntegra y verificable), `acceptance_method` y `evidence_ref`.
- **FR-009**: El registro de IP y user agent MUST evaluarse bajo criterios de necesidad y proporcionalidad; si se incluyen, deben minimizarse (p. ej., truncamiento) y regirse por la política de conservación aprobada. Por defecto no se almacenan completos.
- **FR-010**: La aceptación contractual de empresa o comercio MUST validar que el actor tenga capacidad de representación autorizada al momento del evento.

**Seguridad e integridad**

- **FR-011**: El acceso a eventos y exportaciones MUST aplicar deny-by-default, autorización server-side, aislamiento multi-tenant y prevención de IDOR; todo acceso administrativo MUST quedar auditado.
- **FR-012**: Los eventos MUST ser protegidos contra alteraciones (p. ej., append-only desde la aplicación, restricciones en base de datos y sellos o hash encadenado por lote), **sin diseñar una inmutabilidad absoluta** que impida cumplir obligaciones de eliminación o anonimización aprobadas.
- **FR-013**: Las solicitudes MUST ser idempotentes mediante `idempotency_key`; **la unicidad de solicitudes NO debe impedir** otorgar, retirar y volver a otorgar consentimiento ni registrar múltiples ciclos legítimos. El estado efectivo del consentimiento se reconstruye desde su historial.
- **FR-014**: La generación de exportación (con efectos persistentes y auditoría) MUST usar POST; la descarga MUST requerir autorización y token de un solo uso, sin URLs públicas ni evidencia previsible.
- **FR-015**: La conservación y eliminación/anonimización de eventos MUST seguir la política aprobada en D-11 y coordinarse con respaldos cifrados, sin borrar obligaciones fiscales o contractuales vigentes.

**Experiencia de usuario**

- **FR-016**: Las pantallas MUST ser mobile-first, accesibles (contraste AA, foco visible, etiquetas y errores anunciados) y en español.
- **FR-017**: Las casillas de consentimiento opcional MUST NO estar preseleccionadas; cada finalidad MUST ser independiente y ofrecer acceso al documento completo.
- **FR-018**: El usuario MUST poder consultar el historial de versiones aceptadas y retirar consentimientos cuando corresponda.
- **FR-019**: El rechazo de marketing o cookies opcionales MUST NO bloquear funcionalidades esenciales de la plataforma.

**Independencia**

- **FR-020**: La feature MUST ser independiente del MCP nativo de Nonify y del lanzamiento editorial; no depende de `feat/nonify-mcp` ni de publicar páginas pendientes.

### Key Entities

- **LegalDocumentVersion**: `document_id`, `version`, `sha256`, `presented_content_ref`, `published_at`, `effective_from`, `effective_until`, `change_classification`, `approved`, `approved_by`, `approved_at`, `source_file`.
- **AcceptanceOrConsentEvent**: `id`, `event_type`, `document_version_id`, `actor_user_id` o `anonymous_ref`, `organization_id`/`merchant_id`, `role_at_event`, `representation_capacity`, `occurred_at_utc`, `presented_text_ref`, `acceptance_method`, `evidence_ref`, `supersedes_id`, `integrity_hash`, `retention_until`.
- **EvidenceExport**: `id`, `requested_by`, `scope`, `filters`, `checksum`, `created_at`, `audit_ref`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% de las aceptaciones contractuales registradas permiten reconstruir documento, versión, SHA-256, texto presentado, actor, capacidad y timestamp UTC sin reconstrucciones manuales.
- **SC-002**: 0 eventos duplicados ante reintentos o doble envío de la misma solicitud.
- **SC-003**: 100% de los intentos de acceso o exportación entre tenants o sin capacidad de representación son rechazados server-side y auditados.
- **SC-004**: 100% de los consentimientos opcionales se registran con casillas no preseleccionadas y por finalidad independiente; 0 bloqueos de funcionalidad esencial por rechazo de marketing.
- **SC-005**: Los cambios materiales exigen reaceptación y las correcciones editoriales no la exigen, con 100% de coincidencia con la clasificación aprobada.
- **SC-006**: Toda exportación autorizada es verificable por checksum y deja rastro en auditoría.
- **SC-007**: La política de conservación/eliminación se aplica sin contradecir inmutabilidad ni obligaciones legales, con evidencia de ejecución.

## Test Coverage *(mandatory)*

Casos requeridos antes de aprobar la feature (sin implementar en esta fase):

1. Aceptación inicial de términos con documento aprobado y vigente.
2. Representación empresarial autorizada (administrador con capacity verificada).
3. Usuario sin permisos de representación (rechazo sin evento).
4. Cambio material (exige reaceptación y vincula `supersedes_id`).
5. Corrección editorial (no exige reaceptación).
6. Retiro de consentimiento y cese del tratamiento asociado.
7. Duplicación de solicitudes (idempotencia).
8. Aislamiento entre empresas y comercios, incluida manipulación de identificadores (IDOR).
9. Exportación de evidencia autorizada y checksum verificable.
10. Documento no aprobado (`approved=false`).
11. Documento no vigente (fecha futura o expirada).
12. Manipulación de `document_id`, `version` o `sha256` en la petición.
13. Compatibilidad móvil y accesibilidad (375/768/1024 px, foco, contraste, lectores de pantalla).
14. Conservación y eliminación/anonimización conforme a política aprobada.
15. Registro de accesos administrativos a evidencia.

## Assumptions

- Los nueve documentos de `resources/content/legal/` permanecen `approved=false` hasta aprobación expresa; esta feature **no los aprueba**.
- El abogado definirá qué tratamientos tienen base jurídica distinta del consentimiento y cuáles requieren consentimiento específico.
- El abogado y el contador definirán `change_classification` y la política de conservación/eliminación (D-11).
- La plataforma reutilizará autenticación, roles, auditoría y tenancy existentes en Laravel Go, sin introducir el MCP nativo.
- La evidencia se almacenará en PostgreSQL con controles de autorización y retención; la exportación no incluirá más datos personales que los necesarios.
