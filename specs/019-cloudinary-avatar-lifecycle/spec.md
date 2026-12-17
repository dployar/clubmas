# Feature Specification: 019 — Cloudinary Avatar CRUD & Environment Isolation

**Branch**: `019-cloudinary-avatar-lifecycle` · **Created**: 2026-12-17 · **Status**: Draft

## User Scenarios

### US1 — Configuración aislada por entorno (P1)
Como operador, quiero que desarrollo use `nonify/development` y producción `nonify/production` con credenciales propias, sin fallback silencioso a memoria en producción ni escrituras cruzadas.
- **Acceptance**:
  1. Desarrollo lee `CLOUDINARY_*_DEV`; producción `CLOUDINARY_*_PROD`; staging `CLOUDINARY_*_STAGING`; se admite `CLOUDINARY_URL` legado.
  2. `CLOUDINARY_ROOT_FOLDER` por defecto es `nonify/{development|staging|production}`; un valor incoherente con `APP_ENV` falla la configuración.
  3. Producción rechaza `AVATARS_DRIVER=memory`; credenciales parciales/inválidas producen error de configuración y nunca usan memoria.
  4. CI y pruebas usan `AVATARS_DRIVER=memory` y no requieren credenciales reales.

### US2 — CRUD completo y seguro (P1)
Como usuario autorizado quiero crear, ver, reemplazar y eliminar avatares de usuarios, colaboradores, organizaciones y comercios, incluidas acciones de superadmin.
- **Acceptance**:
  1. Create valida autorización, contenido real (JPEG/PNG/WebP), tamaño ≤2 MB y dimensiones máximas; elimina metadatos EXIF innecesarios; sube con public_id opaco; persiste y audita.
  2. Read entrega URLs optimizadas (40/96/256, `f_auto,q_auto`), respeta permisos/tenant, muestra iniciales si no hay imagen y no expone organizaciones en páginas públicas.
  3. Update sube la nueva, persiste con control optimista, y solo tras confirmar elimina la anterior; si falla la subida o la persistencia conserva la anterior y limpia la nueva.
  4. Delete retira la referencia, elimina el recurso propio del entorno, invalida caché, audita y es idempotente; fallos externos crean tarea persistente de reintento.
  5. No se borran recursos de otro entorno ni avatares legados `clubmas/...`.

### US3 — Orphan management and legacy compatibility (P2)
- Tareas persistentes `avatar_cleanup_tasks` con job de reintento; comando de reconciliación en dry-run.
- Los avatares existentes `clubmas/...` siguen sirviéndose; no se mueven/renombran/eliminan automáticamente; plan de migración documentado.

### US4 — UI accesible (P2)
- AvatarField permite seleccionar, previsualizar, cambiar, eliminar con confirmación, indica carga, muestra error y permite reintentar; operable con teclado y en móvil Chromium/WebKit.
- Avatar muestra fallback de iniciales y evita layout shift.

## Requirements
- FR-001 config resolution + validation; FR-002 env folder isolation; FR-003 CRUD endpoints reutilizados; FR-004 image validation/EXIF/dimensions; FR-005 opaque IDs; FR-006 optimistic concurrency; FR-007 persistent cleanup retries; FR-008 legacy compatibility; FR-009 reconciler dry-run; FR-010 UI states/accessibility; FR-011 CSP host Cloudinary; FR-012 tests/CI memory; FR-013 docs/legal inventory without publishing.
- NFR: no secrets in code/logs; GA4 off; no legal publication; no writes to Cloudinary production in this task.

## Success Criteria
- Tests unit/integration/feature/E2E pass; live dev upload/replace/delete verified using synthetic image and resources cleaned; production config verified without writes.
