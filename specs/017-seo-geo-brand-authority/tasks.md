# Tasks: SEO, GEO, rendimiento web y autoridad de marca de Nonify

**Input**: Design documents from `/specs/017-seo-geo-brand-authority/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Se incluyen tareas de prueba porque la constitución del proyecto (principio IX) y el
plan exigen verificación automatizada de los flujos críticos. Las pruebas de cada historia se
escriben antes de su implementación.

**Organization**: Tareas agrupadas por historia de usuario para permitir implementación y prueba
independientes. **Todo el trabajo de código se ejecuta en `.worktrees/017-seo-geo-brand-authority`.**

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Puede ejecutarse en paralelo (archivos distintos, sin dependencias pendientes)
- **[Story]**: Historia de usuario a la que pertenece (US1…US13)
- Cada tarea incluye rutas exactas de archivo

## Path Conventions

Monolito Laravel Go: `handlers/`, `services/`, `middleware/`, `routes/`, `resources/`, `tests/`,
`docker/` y `public/` en la raíz del repositorio (worktree).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Preparar el entorno aislado y las herramientas de verificación.

- [x] T001 Crear el worktree `.worktrees/017-seo-geo-brand-authority` desde `main` y copiar `specs/017-seo-geo-brand-authority/` al worktree
- [x] T002 Crear los directorios `resources/content/legal/`, `resources/content/recursos/`, `public/images/og/` y `tests/e2e/` en el worktree
- [x] T003 [P] Añadir `@playwright/test` como devDependency y los scripts `test:e2e` en `package.json` y `playwright.config.ts`
- [x] T004 [P] Extender el embed de `resources/resources.go` para incluir `content` además de `views`
- [x] T005 [P] Capturar la línea de base cruda de la auditoría del 2026-12-16 en `docs/reviews/seo-baseline-capture-2026-12-16.md` (el inventario estructurado se completa en T090)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Servicios, layout y middleware que todas las historias necesitan.

**⚠️ CRITICAL**: Ninguna historia puede comenzar hasta completar esta fase.

- [x] T006 Extender `services/site/settings.go` con el modelo `Landing` ampliado, preservando valores por defecto y compatibilidad del JSON existente (data-model.md: `SiteSetting.contact_email`, `SiteSetting.contact_phone`, `SiteSetting.instagram`, `SiteSetting.facebook`, `SiteSetting.verified_profiles`, `SiteSetting.terms_url`, `SiteSetting.privacy_url`, `SiteSetting.faq_url`, `SiteSetting.featured_benefit_id`, `SiteSetting.published_pages`, `SiteSetting.updated_at`)
- [x] T007 [P] Crear el registro de metadatos por ruta en `services/site/seo.go` con tipos y validaciones (data-model.md: `SeoPage.path`, `SeoPage.title`, `SeoPage.description`, `SeoPage.type`, `SeoPage.canonical`, `SeoPage.robots`, `SeoPage.image`, `SeoPage.schemas`, `SeoPage.sitemap`, `SeoPage.approvalKey`)
- [x] T008 [P] Crear los constructores de entidad y schema en `services/site/schema.go` (data-model.md: `OrganizationIdentity.name`, `OrganizationIdentity.url`, `OrganizationIdentity.logo`, `OrganizationIdentity.description`, `OrganizationIdentity.developer`, `OrganizationIdentity.applicationCategory`, `OrganizationIdentity.sameAs`, `OrganizationIdentity.contactPoint`)
- [x] T009 [P] Crear la fuente única de preguntas frecuentes en `services/site/faq.go` (data-model.md: `FAQEntry.id`, `FAQEntry.category`, `FAQEntry.question`, `FAQEntry.answer`, `FAQEntry.visible`, `FAQEntry.schemaEligible`, `FAQEntry.source`)
- [x] T010 [P] Crear el cargador y validador de contenido embebido en `services/site/content.go` (data-model.md: `LegalDocument.file`, `LegalDocument.approved`, `LegalDocument.body`, `ResourceArticle.file`, `ResourceArticle.approved`, `ResourceArticle.body`)
- [x] T011 [P] Implementar `middleware/security_headers.go` con HSTS condicionado a HTTPS, Referrer-Policy, Permissions-Policy y CSP report-only (data-model.md: `SecurityHeaderPolicy.Strict-Transport-Security`, `SecurityHeaderPolicy.Referrer-Policy`, `SecurityHeaderPolicy.Permissions-Policy`, `SecurityHeaderPolicy.Content-Security-Policy-Report-Only`, `SecurityHeaderPolicy.X-Frame-Options`, `SecurityHeaderPolicy.X-Content-Type-Options`)
- [x] T012 Registrar el middleware global y completar `head.Config.Defaults` (canonical, OG, Twitter, iconos, manifest, preconnect, Organization/WebSite) en `bootstrap/app.go`
- [x] T013 Crear el layout público compartido `resources/views/public/layout.html` y los parciales `resources/views/public/partials/header.html`, `resources/views/public/partials/footer.html`, `resources/views/public/partials/cta.html`
- [x] T014 Migrar el CSS inline de `resources/views/public/home.html` a `resources/css/app.css` y unificar la carga de tipografías Inter + Space Grotesk en el layout
- [x] T015 Registrar el esqueleto de rutas públicas nuevas y `/llms.txt` con nombres en `routes/web.go`
- [x] T016 [P] Añadir helpers de aserción SEO (canonical, OG, Twitter, JSON-LD, cabeceras) en `tests/feature/seo_helpers_test.go`
- [x] T017 [P] Crear la prueba E2E de viewports en `tests/e2e/mobile-overflow.spec.ts` para 320, 375 y 390 px

**Checkpoint**: Servicios, layout y middleware listos; las historias pueden implementarse en paralelo.

---

## Phase 3: User Story 1 - Confianza, privacidad y cumplimiento (Priority: P1) 🎯 MVP

**Goal**: Publicar `/privacidad` y `/terminos` con textos aprobados, enlaces de footer y aviso junto al formulario de demo.

**Independent Test**: `GET /privacidad` y `GET /terminos` responden 200 cuando están aprobadas; el footer enlaza ambas; el formulario sigue enviando y muestra el aviso de privacidad.

### Tests for User Story 1

- [x] T018 [P] [US1] Escribir pruebas de rutas legales, 404 sin aprobación, footer y aviso en `tests/feature/seo_content_test.go` y `tests/feature/seo_publication_gates_test.go`

### Implementation for User Story 1

- [x] T019 [P] [US1] Redactar los borradores legales y su metadata versionada en `resources/content/legal/privacidad.html`, `resources/content/legal/terminos.html` y `resources/content/legal/index.json` (data-model.md: `LegalDocument.slug`, `LegalDocument.title`, `LegalDocument.version`, `LegalDocument.approved`, `LegalDocument.approved_at`, `LegalDocument.approved_by`, `LegalDocument.updated_at`, `LegalDocument.corporate_info`)
- [x] T020 [US1] Implementar los handlers `Privacy` y `Terms` con compuerta de aprobación en `handlers/public/content.go`
- [x] T021 [US1] Renderizar las páginas legales con identidad corporativa y canales de contacto en `resources/views/public/page.html`
- [x] T022 [US1] Registrar `/privacidad` y `/terminos` en `routes/web.go`
- [x] T023 [US1] Añadir los enlaces legales al footer del layout y el aviso de privacidad junto al formulario de demo en `resources/views/public/partials/footer.html` y `resources/views/public/home.html`
- [x] T024 [US1] Extender el panel de contenido para publicar/despublicar textos legales (nunca para aprobarlos) en `resources/js/pages/Admin/Content.vue` y `handlers/admin`, respetando la precedencia de data-model.md §1

**Checkpoint**: US1 funcional e independiente; el resto de las páginas legales se puede validar sin otras historias.

---

## Phase 4: User Story 2 - Experiencia móvil sin errores (Priority: P1)

**Goal**: Eliminar overflow horizontal y recortes en 320/375/390 px sin regresiones en tablet/escritorio.

**Independent Test**: `bunx playwright test tests/e2e/mobile-overflow.spec.ts` pasa en los tres viewports y el formulario es operable.

### Tests for User Story 2

- [x] T025 [P] [US2] Completar la prueba E2E con aserciones de `scrollWidth <= innerWidth`, visibilidad de hero/tarjetas/CTA y operabilidad del formulario en `tests/e2e/mobile-overflow.spec.ts`

### Implementation for User Story 2

- [x] T026 [US2] Ajustar el layout público y los grids con `min-width: 0`, medios fluidos y paddings adaptativos en `resources/css/app.css`
- [x] T027 [US2] Corregir el hero, las tarjetas de ganadores, los pasos, el CTA y el formulario de la landing en `resources/views/public/home.html`
- [x] T028 [US2] Corregir comercio, beneficio y páginas de contenido en `resources/views/public/merchant.html`, `resources/views/public/benefit.html` y `resources/views/public/page.html`
- [x] T029 [US2] Verificar tablet/escritorio (768/1024/1440 px) y registrar capturas y resultados en `docs/reviews/seo-mobile-verification.md`

**Checkpoint**: US2 verificable de forma independiente en cualquier página pública.

---

## Phase 5: User Story 3 - SEO técnico y metadatos (Priority: P1)

**Goal**: Metadatos únicos, canonical, sitemap, robots, OG/Twitter, imagen social, favicons, 404 real y `noindex` en rutas privadas.

**Independent Test**: Rastrear el sitio local y comprobar title/description únicos, canonical, sitemap, robots, OG/Twitter, imagen 1200×630, 404 real y `noindex` en auth/paneles.

### Tests for User Story 3

- [x] T030 [P] [US3] Escribir pruebas de metadatos, canonical, OG/Twitter, sitemap, robots, 404 y `noindex`, incluyendo 57 caracteres de title y 146 de description en el homepage cuando `SeoPage.approved=true` (mientras sea borrador, asertar los valores borrador documentados) en `tests/feature/seo_test.go`

### Implementation for User Story 3

- [x] T031 [US3] Completar el registro de metadatos de todas las rutas públicas y privadas en `services/site/seo.go`, importando y validando `04-titles-and-descriptions.csv` cuando exista; cada entrada declara su estado de aprobación (data-model.md: `SeoPage.approved`) y los borradores quedan como `approved=false` hasta la aprobación del propietario
- [x] T032 [US3] Crear la imagen social real de 1200×630 en `public/images/og/nonify-og-1200x630.png` y su fuente SVG, con prueba de dimensiones en `tests/unit/og_image_test.go`
- [x] T033 [US3] Declarar favicons, apple-touch-icon y manifest en `resources/views/public/layout.html`
- [x] T034 [US3] Extender el sitemap para incluir páginas estáticas aprobadas y excluir rutas privadas en `handlers/public/seo.go` (data-model.md: `SitemapEntry.loc`, `SitemapEntry.lastmod`, `SitemapEntry.changefreq`, `SitemapEntry.priority`)
- [x] T035 [US3] Reescribir `robots.txt` para permitir el rastreo necesario, declarar el sitemap y documentar la política de IA en `handlers/public/seo.go`
- [x] T036 [US3] Añadir `noindex, nofollow` a los grupos de invitado, autenticación, enrollment y API HTML en `routes/web.go`
- [x] T037 [US3] Añadir `noindex` y metadatos mínimos a la página de error en `resources/views/errors/404.html`
- [x] T038 [US3] Verificar que rutas inexistentes, recursos ocultos y contenido desaprobado devuelven 404 real en `tests/feature/seo_test.go`

**Checkpoint**: US3 cubre la base técnica; US4, US6, US9 y US10 se apoyan en su registro de metadatos.

---

## Phase 6: User Story 4 - Datos estructurados y entidad digital (Priority: P1)

**Goal**: JSON-LD válido de Organization, WebSite y SoftwareApplication, con relación Nonify–Dployar y `sameAs` solo verificado.

**Independent Test**: Validar el JSON-LD en Schema Markup Validator sin errores y comprobar coherencia con el contenido visible.

### Tests for User Story 4

- [x] T039 [P] [US4] Escribir pruebas de parseo, tipos, ausencia de nulos, relación Dployar, `sameAs` y ausencia de `Offer`, `AggregateRating` y `Review` no respaldados en `tests/feature/seo_schema_test.go`

### Implementation for User Story 4

- [x] T040 [US4] Implementar `WebPage` por ruta y `Organization`/`WebSite` globales en `services/site/schema.go`
- [x] T041 [US4] Implementar `SoftwareApplication` con publisher/desarrollador Dployar en `services/site/schema.go`
- [x] T042 [US4] Filtrar `sameAs` desde perfiles verificados y omitirlo cuando el conjunto esté vacío en `services/site/schema.go` (data-model.md: `OfficialProfile.platform`, `OfficialProfile.url`, `OfficialProfile.verified`, `OfficialProfile.checked_at`)
- [x] T043 [US4] Verificar que schema y contenido visible no se contradicen y registrar la validación externa en `docs/reviews/seo-schema-validation.md`

**Checkpoint**: US4 independiente de las páginas comerciales; se puede validar en `/`, comercios y beneficios.

---

## Phase 7: User Story 5 - Seguridad de la superficie pública (Priority: P1)

**Goal**: HTTPS con HSTS, Referrer-Policy y Permissions-Policy, redirecciones coherentes, `/cdn-cgi/` funcional y cero regresiones de auth.

**Independent Test**: Inspeccionar cabeceras HTTP públicas, probar login/logout/formularios y comprobar redirecciones de host y `/cdn-cgi/`.

### Tests for User Story 5

- [x] T044 [P] [US5] Escribir pruebas de cabeceras, ausencia de `includeSubDomains`, `noindex` y regresión de auth/CSRF en `tests/feature/seo_geo_test.go` y `tests/feature/seo_canonical_test.go`

### Implementation for User Story 5

- [x] T045 [US5] Añadir la redirección `www`→apex y la exclusión `^~ /cdn-cgi/` en `docker/nginx.production.conf.template`, validar la sintaxis con `nginx -t` y comprobar que las solicitudes RUM de Cloudflare (`/cdn-cgi/rum`) no sufren redirección ni errores CORS (data-model.md: `RedirectRule.from`, `RedirectRule.to`, `RedirectRule.status`, `RedirectRule.exclude`, `RedirectRule.environment`)
- [x] T046 [US5] Añadir HSTS a la respuesta de redirección HTTP→HTTPS sin duplicar la cabecera de la app en `docker/nginx.production.conf.template`
- [x] T047 [US5] Evaluar la CSP con la app en ejecución y documentar la decisión de pasar a *enforce* en `docs/reviews/seo-csp-evaluation.md`
- [x] T048 [US5] Ejecutar login, logout, envío de formulario y sesión expirada para verificar que no hay regresiones en `tests/feature/auth_test.go` y `tests/feature/leads_test.go`

**Checkpoint**: US5 no debilita controles existentes y es verificable sin depender del resto de historias.

---

## Phase 8: User Story 6 - Arquitectura comercial por audiencia (Priority: P2)

**Goal**: Publicar `/empresas`, `/comercios` y `/colaboradores` con ≥600 palabras, metadata, H1, CTA y enlaces.

**Independent Test**: Cada ruta responde 200, tiene metadata/H1/canonical propios, ≥600 palabras, CTA de audiencia, enlace desde navegación/footer y presencia en sitemap.

### Tests for User Story 6

- [x] T049 [P] [US6] Escribir pruebas de status, H1, metadata, ≥600 palabras, ausencia de contenido duplicado entre audiencias, CTA, enlaces y sitemap en `tests/feature/seo_commercial_test.go`

### Implementation for User Story 6

- [x] T050 [P] [US6] Redactar el contenido de `/empresas` en `resources/views/public/empresas.html` (data-model.md: `CommercialPage.audience`, `CommercialPage.path`, `CommercialPage.title`, `CommercialPage.description`, `CommercialPage.h1`, `CommercialPage.sections`, `CommercialPage.wordCount`, `CommercialPage.cta`, `CommercialPage.linkedFrom`, `CommercialPage.approved`, `CommercialPage.sitemap`)
- [x] T051 [P] [US6] Redactar el contenido de `/comercios` en `resources/views/public/comercios.html`
- [x] T052 [P] [US6] Redactar el contenido de `/colaboradores` en `resources/views/public/colaboradores.html`
- [x] T053 [US6] Implementar handlers y compuerta `published_pages` (clave `commercial`) en `handlers/public/content.go`
- [x] T054 [US6] Registrar las tres rutas en `routes/web.go`
- [x] T055 [US6] Enlazar las tres páginas desde header y footer en `resources/views/public/layout.html`
- [x] T056 [US6] Incluir las páginas aprobadas en el sitemap en `handlers/public/seo.go`

**Checkpoint**: Las tres páginas se validan por audiencia de forma independiente.

---

## Phase 9: User Story 7 - Rendimiento y Core Web Vitals (Priority: P2)

**Goal**: Una sola estrategia de tipografías, recursos optimizados, caché inmutable y medición comparable antes/después.

**Independent Test**: Inspeccionar una única hoja de fuentes, cabeceras de caché de `/build/` y `/images/`, ausencia de caché pública en respuestas privadas y dos informes de medición comparables.

### Tests for User Story 7

- [x] T057 [P] [US7] Escribir pruebas de carga única de fuentes, cabeceras de caché y `no-store`/`private` en respuestas privadas en `tests/feature/seo_regression_test.go` y `tests/feature/seo_geo_test.go`

### Implementation for User Story 7

- [x] T058 [US7] Unificar la hoja de tipografías y `preconnect` en el layout y en `resources/views/app.html`
- [x] T059 [US7] Optimizar imágenes y recursos estáticos (dimensiones, `loading`, formatos) en `resources/views/public/` y `public/images/`
- [x] T060 [US7] Configurar caché de `/build/` y `/images/` con `proxy_hide_header Cache-Control` en `docker/nginx.production.conf.template` y `docker/nginx.conf`
- [x] T061 [US7] Garantizar que respuestas autenticadas o con datos personales no reciban caché pública en `middleware/` y `docker/nginx.production.conf.template`, con prueba de envío de formulario, sesión y CSRF tras los cambios de caché
- [x] T062 [US7] Medir Lighthouse antes y después con la misma versión, emulación móvil, throttling y mediana de 3 ejecuciones, verificando LCP, INP y CLS; guardar ambos informes en `docs/reviews/seo-lighthouse.md`

**Checkpoint**: US7 no altera funcionalidad ni seguridad y deja evidencia medible.

---

## Phase 10: User Story 8 - Confianza comercial y conversión (Priority: P2)

**Goal**: Información verificable, ausencia de placeholders/testimonios ficticios, FAQ consistente y CTA funcionales.

**Independent Test**: Revisar identidad corporativa, canales, seguridad, capturas reales, ausencia de placeholders y FAQ; probar formularios y CTA.

### Tests for User Story 8

- [x] T063 [P] [US8] Escribir pruebas de ausencia de placeholders/testimonios no autorizados, FAQ comercial y funcionamiento de CTA en `tests/feature/seo_regression_test.go` y `tests/feature/seo_publication_gates_test.go`

### Implementation for User Story 8

- [x] T064 [US8] Eliminar u ocultar secciones comerciales vacías o placeholders en `resources/views/public/home.html` y páginas comerciales
- [x] T065 [US8] Implementar la página `/preguntas-frecuentes` desde `services/site/faq.go` en `resources/views/public/faq.html` y `handlers/public/content.go`
- [x] T066 [US8] Mostrar identidad corporativa, canales oficiales, seguridad y tratamiento de datos en `resources/views/public/empresas.html`, `resources/views/public/comercios.html` y `resources/views/public/colaboradores.html`
- [x] T067 [US8] Sustituir capturas o ilustraciones no reales por material real autorizado y eliminar testimonios/logos sin permiso en `resources/views/public/` y `public/images/`
- [x] T068 [US8] Verificar que todo CTA y formulario funciona, que las condiciones de la FAQ coinciden con la constitución y que el contenido refleja las capacidades reales del producto en `resources/views/public/partials/cta.html` y `services/site/faq.go`

**Checkpoint**: US8 es verificable con revisión de contenido y envío real de formularios.

---

## Phase 11: User Story 9 - GEO, AEO y descubrimiento mediante IA (Priority: P2)

**Goal**: `/llms.txt` factual con enlaces válidos, FAQPage consistente y definiciones coherentes para asistentes de IA.

**Independent Test**: `GET /llms.txt` responde 200 `text/plain`; todos sus enlaces son válidos; FAQPage coincide con la FAQ visible; sin datos privados.

### Tests for User Story 9

- [x] T069 [P] [US9] Escribir pruebas de `Content-Type`, enlaces válidos, privacidad y FAQ visible == FAQPage en `tests/feature/seo_geo_test.go`

### Implementation for User Story 9

- [x] T070 [US9] Implementar el handler `/llms.txt` con definición, relación Dployar, páginas oficiales, FAQ y contacto en `handlers/public/llms.go`
- [x] T071 [US9] Registrar `/llms.txt` con caché pública de una hora en `routes/web.go`
- [x] T072 [US9] Emitir FAQPage JSON-LD solo cuando la FAQ está visible, desde la misma fuente en `services/site/schema.go`
- [x] T073 [US9] Documentar la política de rastreo/entrenamiento de IA en `robots.txt` y en la sección correspondiente de `llms.txt`
- [x] T074 [US9] Revisar que definiciones, FAQ y schema no se contradicen entre páginas en `docs/reviews/seo-geo-consistency.md`

**Checkpoint**: US9 depende de FAQ (foundational) y metadatos (US3), pero se valida con comandos propios.

---

## Phase 12: User Story 10 - Centro de recursos y autoridad temática (Priority: P3)

**Goal**: `/recursos` con al menos tres artículos aprobados, metadata única, sitemap, enlaces comerciales y CTA.

**Independent Test**: `/recursos` lista los artículos; cada artículo tiene URL, metadata y H1 únicos, está en el sitemap, enlaza a un comercial y ofrece CTA.

### Tests for User Story 10

- [x] T075 [P] [US10] Escribir pruebas de índice, artículos, 404 no aprobado, metadata, sitemap y enlaces comerciales en `tests/feature/seo_publication_gates_test.go` y `tests/feature/seo_content_test.go`

### Implementation for User Story 10

- [x] T076 [P] [US10] Redactar los tres artículos y su metadata en `resources/content/recursos/`, con revisión editorial de utilidad, verificabilidad, orientación a Paraguay y comprobación de enlaces (data-model.md: `ResourceArticle.slug`, `ResourceArticle.title`, `ResourceArticle.description`, `ResourceArticle.published_at`, `ResourceArticle.updated_at`, `ResourceArticle.approved`, `ResourceArticle.relatedPath`, `ResourceArticle.cta`, `ResourceArticle.sitemap`)
- [x] T077 [US10] Implementar los handlers `ResourcesIndex` y `ResourceShow` en `handlers/public/resources.go`
- [x] T078 [US10] Crear las vistas de índice y artículo en `resources/views/public/resources/index.html` y `resources/views/public/resources/show.html`
- [x] T079 [US10] Registrar las rutas y añadir los artículos aprobados al sitemap y a la navegación en `routes/web.go`, `handlers/public/seo.go` y `resources/views/public/layout.html`
- [x] T080 [US10] Enlazar cada artículo con su página comercial y CTA correspondiente en `resources/views/public/resources/show.html`

**Checkpoint**: US10 requiere aprobación de contenido; con tres artículos aprobados cumple SC-008.

---

## Phase 13: User Story 11 - Autoridad externa y consistencia de marca (Priority: P3)

**Goal**: Documentar y preparar la consistencia de Nonify en Dployar y perfiles oficiales, distinguiendo oportunidades de menciones obtenidas.

**Independent Test**: Revisar el brief de `dployar.com/proyectos/nonify`, la política de perfiles y el registro de menciones; verificar que el enlace oficial apunta a `https://nonify.app/`.

### Implementation for User Story 11

- [x] T081 [US11] Redactar el brief de actualización de `dployar.com/proyectos/nonify` con el posicionamiento actual y el enlace oficial en `docs/reviews/seo-authority.md`; si el propietario autoriza el acceso, ejecutar la actualización, y si no, registrar la tarea como bloqueada con la dependencia externa
- [x] T082 [US11] Documentar la verificación de perfiles oficiales y la política de `sameAs` (incluye data-model.md: `OfficialProfile.platform`, `OfficialProfile.url`, `OfficialProfile.verified`, `OfficialProfile.checked_at`)
- [x] T083 [US11] Buscar y eliminar referencias al posicionamiento histórico anterior en fuentes controladas con `grep` sobre `resources/`, `docs/` y `services/site/`
- [x] T084 [US11] Registrar por separado oportunidades externas y menciones efectivamente obtenidas en `docs/reviews/seo-authority.md`

**Checkpoint**: US11 es externa; el repositorio entrega el brief y el registro, no ejecuta cambios en Dployar sin autorización.

---

## Phase 14: User Story 12 - Analítica, indexación y monitoreo (Priority: P3)

**Goal**: Verificación de buscadores, GA4 consentido, evento de demo y métricas no disponibles en `null`.

**Independent Test**: Con credenciales, las propiedades quedan verificadas y el sitemap enviado; sin credenciales, las métricas se registran como `null` y la dependencia documentada.

### Tests for User Story 12

- [x] T085 [P] [US12] Escribir pruebas de meta de verificación solo con entorno configurado y de ausencia de GA4 sin consentimiento en `tests/feature/seo_analytics_test.go`

### Implementation for User Story 12

- [x] T086 [US12] Añadir metas de verificación de Search Console y Bing desde variables de entorno en `bootstrap/app.go`
- [ ] T087 [US12] Cargar GA4 solo con `GA4_MEASUREMENT_ID` y consentimiento, y medir la solicitud de demo como evento en `resources/views/public/partials/analytics.html` y `resources/js/`
- [x] T088 [US12] Documentar propiedades, credenciales, estado, métricas `null`, línea de base de backlinks/palabras clave y monitoreo de CWV en `docs/reviews/seo-analytics.md` (data-model.md: `AnalyticsProperty.provider`, `AnalyticsProperty.identifier`, `AnalyticsProperty.verification`, `AnalyticsProperty.status`, `AnalyticsProperty.consentRequired`)
- [x] T089 [US12] Enviar el sitemap a los buscadores autorizados cuando existan credenciales; si no, registrar el bloqueo y el resultado externo en `docs/reviews/seo-analytics.md`

**Checkpoint**: US12 no inventa métricas; la parte automatizable se prueba y la externa queda documentada.

---

## Phase 15: User Story 13 - Reevaluación y prevención de regresiones (Priority: P3)

**Goal**: Comparar el estado posterior con la auditoría original usando la misma metodología y distinguir indicadores externos.

**Independent Test**: Repetir las seis consultas de descubrimiento y las dimensiones auditadas el 2027-01-15, comparar con 49/100 y marcar lo no desplegado.

### Implementation for User Story 13

- [x] T090 [US13] Registrar la línea de base y el inventario de dimensiones auditadas en `docs/reviews/seo-baseline-2026-12-16.md` (data-model.md: `AuditMetric.name`, `AuditMetric.baseline`, `AuditMetric.current`, `AuditMetric.source`, `AuditMetric.methodology`, `AuditMetric.status`)
- [x] T091 [US13] Escribir el procedimiento reproducible de reevaluación para el 2027-01-15 en `docs/reviews/seo-reevaluation-procedure.md`
- [x] T092 [US13] Crear la plantilla del informe comparativo que separa Health Score, indicadores externos y tareas no desplegadas en `docs/reviews/seo-reevaluation-template.md`
- [x] T093 [US13] Ejecutar una comparación preliminar con los datos disponibles y marcar explícitamente lo pendiente en `docs/reviews/seo-reevaluation-preliminary.md` (la plantilla del 2027-01-15 queda en T092)

**Checkpoint**: US13 cierra el ciclo sin fabricar resultados cuando faltan fuentes.

---

## Phase 16: Polish & Cross-Cutting Concerns

**Purpose**: Verificación final, documentación y consistencia.

- [x] T094 [P] Actualizar `docs/design-system.md` y la documentación de despliegue con la superficie pública y las cabeceras nuevas
- [x] T095 [P] Añadir una prueba de regresión que recorra todas las rutas públicas, enlaces internos y assets referenciados, y valide status, metadata, canonical, H1 única, sitemap y ausencia de enlaces rotos en `tests/feature/seo_regression_test.go`
- [x] T096 Verificar WCAG 2.2 AA en las páginas públicas con axe y revisión manual de contraste, foco visible, teclado y estados que no dependan solo del color, registrando resultados en `docs/reviews/seo-accessibility.md`
- [x] T097 Ejecutar `go test ./...` y corregir cualquier fallo
- [x] T098 Ejecutar `bun run types:check`, `bun run check` y `bun run build`
- [x] T099 Ejecutar `bunx playwright test` en 320/375/390 px
- [x] T100 Validar `quickstart.md` completo y registrar resultados y dependencias en `docs/reviews/seo-quickstart-results.md`
- [x] T101 Revisar seguridad: autorización, CSRF, sesiones, `noindex`, caché privada y ausencia de datos personales en metadatos/schema/sitemap/llms
- [x] T102 Revisar que no se publicaron textos legales, comerciales o educativos sin aprobación del propietario en `resources/content/` y `resources/views/public/`
- [x] T103 Confirmar el worktree limpio y crear los commits con Conventional Commits (por ejemplo `feat(seo): ...`)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Fase 1)**: sin dependencias.
- **Foundational (Fase 2)**: depende de Setup y bloquea todas las historias.
- **User Stories (Fases 3–15)**: dependen de Foundational.
  - Pueden ejecutarse en paralelo si hay capacidad.
  - O en orden de prioridad: P1 (US1–US5), P2 (US6–US9), P3 (US10–US13).
- **Polish (Fase 16)**: depende de las historias deseadas.

### User Story Dependencies

- **US1, US2, US5**: independientes tras Foundational.
- **US3**: base de metadatos para US4, US6, US9, US10.
- **US4**: comparte `services/site/schema.go` con US9; US4 crea los constructores y US9 añade FAQPage.
- **US6**: depende de US3 (metadata) y de la compuerta `published_pages` (clave `commercial`).
- **US7**: independiente; toca layout y Nginx.
- **US8**: toca FAQ, que US9 necesita; US8 antes que US9.
- **US9**: depende de US3 y US8.
- **US10**: depende de US3 y del cargador de contenido.
- **US11, US12, US13**: externas/documentales; pueden ir después de US3.

### Within Each User Story

- Las pruebas se escriben primero y deben fallar antes de implementar.
- Servicios antes que handlers; handlers antes que rutas/vistas.
- Contenido aprobado antes de publicar.
- Cada historia se valida antes de pasar a la siguiente prioridad.

### Parallel Opportunities

- Setup: T003, T004 y T005.
- Foundational: T007–T011 y T016–T017.
- US1: T018 y T019 (contenido legal) en paralelo.
- US2: T025 puede prepararse mientras se implementa T026.
- US3: T030 en paralelo con la preparación del asset T032.
- US4: T039 en paralelo con T040–T042.
- US6: T050, T051 y T052 en paralelo.
- US10: T075 y T076 en paralelo.
- Polish: T094 y T095.

---

## Parallel Example: User Story 6

```bash
# Redactar las tres páginas comerciales en paralelo (archivos distintos):
Task: "Redactar /empresas en resources/views/public/empresas.html"
Task: "Redactar /comercios en resources/views/public/comercios.html"
Task: "Redactar /colaboradores en resources/views/public/colaboradores.html"
```

## Parallel Example: User Story 1

```bash
# Las pruebas y los borradores legales no comparten archivo:
Task: "Escribir pruebas legales en tests/feature/seo_content_test.go"
Task: "Redactar borradores en resources/content/legal/"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Completar Setup y Foundational.
2. Implementar US1 (legal, privacidad, footer).
3. **DETENERSE Y VALIDAR**: probar `/privacidad`, `/terminos`, footer y formulario.
4. Demostrar si el propietario aprobó los textos.

### Incremental Delivery

1. Setup + Foundational → base lista.
2. US1 → validar (MVP legal).
3. US2 y US3 → móvil y SEO técnico.
4. US4 y US5 → entidad digital y seguridad.
5. US6–US9 → arquitectura comercial, rendimiento, confianza y GEO.
6. US10–US13 → recursos, autoridad externa, analítica y reevaluación.
7. Polish → verificación completa.

### Parallel Team Strategy

Con varios agentes/desarrolladores:

1. Equipo completa Setup + Foundational.
2. Luego:
   - Agente A: US1 + US2 (P1 de experiencia).
   - Agente B: US3 + US4 (metadatos y schema).
   - Agente C: US5 + US7 (seguridad y rendimiento).
   - Agente D: US6 + US8 (comercial y confianza).
   - Agente E: US9 + US10 (GEO y recursos).
   - Agente F: US11–US13 (externo, analítica y reevaluación).
3. Integrar en orden de prioridad y re-ejecutar checks.

---

## Notes

- `[P]` = archivos distintos y sin dependencia pendiente.
- `[USn]` traza la tarea a la historia de la especificación.
- Cada historia es completable y verificable por separado.
- Verificar que las pruebas fallan antes de implementar.
- Commit por tarea o grupo lógico con Conventional Commits.
- No marcar tareas completas si los checks fallan.
- Las dependencias externas se registran; no se simulan resultados.

---

## Phase 17: User Story 6 - Ampliación: página de precios (Priority: P2)

**Goal**: Publicar `/precios` con calculadora, metadatos aprobados y una única fuente de condiciones comerciales.

**Independent Test**: `/precios` responde 200, muestra el H1 y los precios, la calculadora coincide con el servidor, el CSV tiene nueve filas, la página no se indexa ni aparece en el sitemap mientras no esté aprobada.

- [x] T104 Registrar `/precios` en `services/site/seo.go` sin alterar las ocho rutas aprobadas
- [x] T105 Regenerar `04-titles-and-descriptions.csv` y documentar la revisión en `docs/reviews/seo-metadata-revision-2026-12-17-precios.md`
- [x] T106 Centralizar las condiciones comerciales en `services/site/pricing.go`
- [x] T107 Implementar el handler `Precios` y la vista `resources/views/public/precios.html`
- [x] T108 Implementar la calculadora `resources/js/pricing.ts` leyendo los precios desde atributos `data-*`
- [x] T109 Enlazar `/precios` en header, footer y resumen de la homepage
- [x] T110 Añadir SoftwareApplication + Offer (PYG) y excluir la página del sitemap mientras no esté aprobada
- [x] T111 Añadir pruebas unitarias, de feature y E2E en `tests/unit/site_pricing_test.go`, `tests/feature/pricing_page_test.go` y `tests/e2e/pricing.spec.ts`
- [x] T112 Generar capturas móvil y escritorio en `docs/reviews/pricing/`


---

## Historial de ampliaciones autorizadas (2026-12-17)

Estas extensiones fueron autorizadas por el propietario después del plan inicial. No se
modificaron retroactivamente los requisitos originales; cada ampliación conserva su origen.

| Ampliación | Origen | Artefactos |
|---|---|---|
| Página de precios y calculadora | Instrucción 2026-12-17 | T104–T112, `services/site/pricing.go`, `tests/unit/site_pricing_test.go` |
| Consentimiento de cookies y GA4 preparado | Instrucción 2026-12-17 | `resources/js/consent.ts`, `tests/e2e/consent.spec.ts`; T087 bloqueada |
| Nueve documentos legales y paquetes de revisión | Instrucción 2026-12-17 | `resources/content/legal/`, `docs/legal/` |
| Optimización móvil y fuentes locales | Instrucción 2026-12-17 | `public/fonts/`, `docs/reviews/mobile-optimization-report.md` |
| Workflows GitHub Actions CI/Security/Lighthouse | Instrucción 2026-12-17 | `.github/workflows/`, `docs/development/ci.md` |
| Remediación de revisión de código (compuertas, canonical, paridad de precios, política de IA) | Instrucción 2026-12-17 | `docs/reviews/code-review-remediation.md` |

### Trazabilidad de pruebas consolidadas

Las pruebas de las tareas T018, T044, T057, T063 y T075 se consolidaron en archivos por área en
lugar de un archivo por tarea. El detalle de cada remediación y su evidencia está en
`docs/reviews/code-review-remediation.md`.
