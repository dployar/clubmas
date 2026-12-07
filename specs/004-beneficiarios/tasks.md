# Tasks: Club Más — Gestionar beneficiarios

**Input**: Historia 4 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `004-beneficiarios`

**Dependencias**: Historia 8.

**Tareas**: T052 a T064 (Fase 5) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 5: Historia 4 - Gestionar beneficiarios (Priority: P1)

**Rama y worktree**: `004-beneficiarios` · **Funcionalidad**: `specs/004-beneficiarios/`

**Objetivo**: Invitaciones, enlace de afiliación con aprobación, estados de membresía y aislamiento institucional

**Prueba independiente**: El administrador invita a un beneficiario, aprueba una solicitud del enlace, suspende una membresía y no accede a datos de otra institución

### Tests for User Story 4

- [ ] T052 [P] [US4] Prueba de invitación y aprobación en `tests/feature/memberships_test.go`
- [ ] T053 [P] [US4] Prueba de estados de membresía en `tests/unit/membership_status_test.go`: solo `active` habilita cupones
- [ ] T054 [P] [US4] Prueba de aislamiento institucional en `tests/feature/tenancy_test.go`: un administrador de la empresa A recibe 404 al acceder a la empresa B
- [ ] T055 [P] [US4] Prueba de cuenta única por correo en `tests/feature/memberships_test.go`: una segunda institución añade membresía sin duplicar usuario

### Implementation for User Story 4

- [ ] T056 [P] [US4] Crear migraciones y modelos de organizaciones en `models/organization.go` y `models/benefit_program.go` según data-model.md: `organizations.kind`, `organizations.email`, `organizations.tax_id`, `organizations.status`, `organizations.enrollment_token`, `benefit_programs.kind`
- [ ] T057 [P] [US4] Crear migraciones y modelos de membresías en `models/organization_membership.go`, `models/invitation.go` y `models/enrollment_request.go` según data-model.md: `organization_memberships.user_id`, `organization_memberships.status`, `organization_memberships.email`, `invitations.token`, `invitations.invited_by`, `invitations.expires_at`, `enrollment_requests.status`, `enrollment_requests.reviewed_by`, `enrollment_requests.rejection_reason`, `invitations.expires_at`, `enrollment_requests.status`
- [ ] T058 [US4] Implementar el servicio de membresías en `services/memberships/service.go`: invitar, solicitar, aprobar, rechazar, activar, suspender y desactivar con auditoría
- [ ] T059 [US4] Implementar policies de institución en `policies/organization.go`
- [ ] T060 [US4] Implementar la gestión de beneficiarios en `handlers/organization/members.go`, `handlers/organization/invitations.go` y `handlers/organization/enrollment.go`
- [ ] T061 [US4] Implementar panel empresarial mínimo en `handlers/organization/dashboard.go` y página `Organization/Dashboard.vue` en `resources/js/pages/`
- [ ] T062 [P] [US4] Crear las páginas `Organization/Members/Index.vue`, `Organization/Members/Invite.vue` y `Organization/Members/Requests.vue` en `resources/js/pages/`
- [ ] T063 [P] [US4] Crear el mailable de invitación y el de aprobación de membresía en `mails/` con vistas en `resources/views/mails/`
- [ ] T064 [US4] Añadir la página de solicitud de acceso por enlace `Auth/Enrollment.vue` en `resources/js/pages/` y su ruta en `routes/web.go`

**Punto de control**: Las historias 8, 5 y 4 funcionan de forma independiente

## Dependencies & Execution Order

Orden dentro de la fase: pruebas primero (deben fallar), luego modelos, servicios, controladores
y páginas. Las tareas marcadas [P] pueden ejecutarse en paralelo.

## Implementation Strategy

Completar la fase, validarla de forma independiente según su "Prueba independiente" y los
escenarios de `specs/001-clubmas-mvp/quickstart.md`, y solicitar autorización antes de integrarla
en `main`.

## Notes

- [P] = archivos distintos, sin dependencias
- Verificar que las pruebas fallan antes de implementar
- Conventional Commits; un commit por tarea o grupo lógico
