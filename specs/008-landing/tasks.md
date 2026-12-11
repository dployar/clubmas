# Tasks: Club Más — Landing pública y solicitud comercial

**Input**: Historia 6 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `008-landing`

**Dependencias**: Historias 5 y 8.

**Tareas**: T099 a T111 (Fase 9) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 9: Historia 6 - Landing pública y solicitud comercial (Priority: P1)

**Rama y worktree**: `008-landing` · **Funcionalidad**: `specs/008-landing/`

**Objetivo**: Landing responsive con todas sus secciones, SEO, formulario de solicitud y revisión por el superadministrador

**Prueba independiente**: Un visitante navega la landing desde el móvil, envía una solicitud y el superadministrador la aprueba

### Tests for User Story 6

- [x] T099 [P] [US6] Prueba de contenido de la landing en `tests/feature/landing_test.go`: secciones y textos obligatorios presentes en el HTML
- [x] T100 [P] [US6] Prueba de solicitud comercial en `tests/feature/leads_test.go`: datos válidos crean la solicitud; datos inválidos no
- [x] T101 [P] [US6] Prueba de SEO en `tests/feature/seo_test.go`: `/sitemap.xml`, `/robots.txt`, URL canónica y `Disallow` de paneles privados
- [x] T102 [P] [US6] Prueba de categorías sin beneficios en `tests/feature/landing_test.go`: se ocultan o se marcan como próximas

### Implementation for User Story 6

- [x] T103 [US6] Crear migración y modelo de solicitudes en `models/commercial_lead.go` según data-model.md: `commercial_leads.kind`, `commercial_leads.trade_name`, `commercial_leads.email`, `commercial_leads.approximate_beneficiaries`, `commercial_leads.status`
- [x] T104 [US6] Crear migración y modelo de ajustes del sitio en `models/site_setting.go` según data-model.md: `site_settings.key`, `site_settings.value`
- [x] T105 [US6] Implementar las vistas de la landing en `resources/views/public/home.html` con HTML semántico y etiquetas de Open Graph
- [x] T106 [US6] Implementar metadatos por página, URL canónica, mapa del sitio y robots en `handlers/public/seo.go` y `handlers/public/landing.go`
- [x] T107 [US6] Implementar el formulario de solicitud con validación y límite de envíos en `handlers/public/leads.go`
- [x] T108 [US6] Implementar la revisión de solicitudes en `handlers/admin/leads.go`: aprobar crea la organización e invita al responsable
- [x] T109 [US6] Implementar la administración de contenido público en `handlers/admin/site_settings.go` y página `Admin/Content.vue` en `resources/js/pages/`
- [x] T110 [US6] Crear el mailable de afiliación empresarial y el de incorporación de comercio en `mails/`
- [x] T111 [US6] Implementar las páginas públicas de comercio y beneficio en `resources/views/public/merchant.html` y `resources/views/public/benefit.html`

**Punto de control**: Las ocho historias P1 funcionan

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
