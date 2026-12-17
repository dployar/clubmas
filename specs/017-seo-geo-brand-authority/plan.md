# Implementation Plan: SEO, GEO, rendimiento web y autoridad de marca de Nonify

**Branch**: `017-seo-geo-brand-authority` | **Date**: 2026-12-16 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/017-seo-geo-brand-authority/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command; its definition describes the execution workflow.

## Summary

La feature convierte la superficie pública de Nonify en una plataforma rastreable, indexable y
comprensible por buscadores y asistentes de IA, preservando la autenticación, las sesiones y el
aislamiento multiempresa existentes. El enfoque técnico es: vistas server-side de Laravel Go con
el paquete `head` y JSON-LD; un registro central de metadatos y entidades en `services/site`;
contenido editorial embebido y versionado con compuerta de aprobación del propietario; middleware
global de cabeceras de seguridad; `robots.txt`, `sitemap.xml` y `llms.txt` dinámicos y coherentes;
páginas comerciales, legales, FAQ y centro de recursos; y una pasada de móvil, rendimiento y caché
sobre la landing pública.

La implementación de código se realiza en el worktree
`.worktrees/017-seo-geo-brand-authority` sobre la rama `017-seo-geo-brand-authority`, creado desde
`main`. Los artefactos de Spec Kit viven en `specs/`, que está ignorado por Git, y se copian al
worktree al iniciar la implementación.

**Nota de identidad**: Nonify es la marca pública del producto (`nonify.app`); Club Más es el
nombre interno del proyecto y de la plataforma descrita en la constitución. Los artefactos de esta
feature usan Nonify para todo lo visible al público y no renombran la base interna del proyecto.

## Technical Context

**Language/Version**: Go 1.27.5 (declarado en `go.mod`), TypeScript 5.9 en modo estricto, Vue 3.5,
Tailwind CSS 4.

**Primary Dependencies**: Laravel Go v0.2.0 (`web`, `routing`, `head`, `head/jsonld`, `middleware`,
`model`, `view`, `config`), Inertia 3, Vite+ (`vite-plus`), PostgreSQL mediante `pgx/v5`.

**Storage**: PostgreSQL existente para `site_settings`; contenido editorial en archivos embebidos
bajo `resources/content`; imágenes estáticas en `public/images`. No se prevén migraciones nuevas.

**Testing**: `go test ./...` (feature tests con `laraveltest` y `tests.New`), `bun run types:check`,
`bun run check`, `bun run build`, y verificación automatizada de viewports móviles con Playwright.

**Target Platform**: Aplicación web monolítica en un VPS Linux con Docker Compose, Nginx y
Cloudflare; navegadores móviles (320–390 px) y de escritorio.

**Project Type**: Aplicación web (monolito modular Laravel Go + frontend Vue/TypeScript).

**Performance Goals**: LCP ≤ 2,5 s, INP ≤ 200 ms y CLS ≤ 0,1 como objetivos sujetos a medición,
reportando laboratorio y campo por separado. Recursos versionados servidos con
`Cache-Control: public, max-age=31536000, immutable`.

**Constraints**: Español (es-PY), guaraníes (PYG) y America/Asuncion. Sin afirmaciones legales,
comerciales, de clientes o de alianzas no aprobadas. Preservar autenticación, autorización, CSRF,
sesiones, rate limiting y aislamiento multiempresa. Sin cambios externos (DNS, Cloudflare, Search
Console, Bing, GA4) sin autorización. Sin migraciones de base de datos salvo justificación
aprobada. La fecha de reevaluación (2027-01-15) es un checkpoint intermedio, no una garantía de
resultados externos.

**Scale/Scope**: Una superficie pública con la landing, 3 páginas comerciales por audiencia,
páginas legales y FAQ, centro de recursos con 3 artículos iniciales, páginas dinámicas de comercios
y beneficios, y 100 requisitos funcionales agrupados en 13 historias de usuario.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principio | Gate | Estado y evidencia |
|---|---|---|
| I. Simplicidad y experiencia de usuario | Mobile-first, flujo claro, sin apps nativas | **Pasa**. Se mejora la experiencia móvil existente sin introducir un flujo paralelo ni una app nativa; los formularios se preservan. |
| II. Arquitectura tecnológica | Stack oficial, monolito modular, sin microservicios | **Pasa**. Se usan paquetes nativos de Laravel Go, vistas, `head` y PostgreSQL existente; no se introduce API REST independiente ni microservicio. |
| III. Compatibilidad con Laravel Go | APIs reales de la versión instalada | **Pasa**. El diseño usa `head.Head`, `head/jsonld`, `middleware.Stack` y vistas documentadas en Laravel Go v0.2.0. |
| IV. Seguridad y privacidad | Authn/authz, tenant, CSRF, mínimo privilegio, sin datos personales en metadatos | **Pasa**. Se añaden cabeceras sin tocar CSRF/sesiones; `noindex` y `robots` no sustituyen autorización; `llms.txt`, schema y sitemap excluyen datos privados. |
| V. Integridad de beneficios y cupones | Sin cambios en reglas de canje | **Pasa**. La feature no modifica generación ni canje; las pruebas existentes deben seguir pasando. |
| VI. Modelo comercial | Condiciones vigentes de la constitución | **Pasa**. La FAQ y las páginas comerciales publican únicamente las condiciones aprobadas (30 días de prueba, Gs. 150.000 mínimo con 15 colaboradores, Gs. 10.000 adicional, 10% anual). |
| VII. Independencia comercial | No presentar prospectos como clientes ni testimonios sin permiso | **Pasa**. Testimonios, logos y alianzas solo se publican con autorización; las secciones vacías se eliminan u ocultan. |
| VIII. Diseño y accesibilidad | Identidad Nonify, WCAG 2.2 AA, español/PYG/Asunción | **Pasa**. Se respeta `docs/design-system.md`, se unifica tipografía Inter + Space Grotesk y se valida contraste/foco/estados. |
| IX. Calidad y pruebas | Pruebas de flujos críticos, TS estricto, sin `any` injustificado | **Pasa**. Se añaden pruebas de metadatos, rutas, cabeceras, sitemap/robots/llms, aprobación de contenido, JSON-LD y móvil. |
| X. Git Worktrees | Desarrollo fuera de `main` en `.worktrees/` | **Pasa con nota**. El *planning* se ejecuta en el workspace local porque `specs/` está ignorado por Git; la implementación se realizará en `.worktrees/017-seo-geo-brand-authority`. |
| XI. Spec-Driven Development | Spec, plan, tareas y pruebas antes de implementar | **Pasa**. Este plan deriva de `spec.md` y genera `research.md`, `data-model.md`, `contracts/` y `quickstart.md`; `tasks.md` se crea con `/speckit.tasks`. |
| XII. Infraestructura y operación | VPS único, PostgreSQL privado, Docker/Nginx, sin servicios de pago injustificados | **Pasa**. Se ajustan Nginx y caché existentes; las herramientas externas (Search Console, Bing, GA4) son gratuitas y requieren credenciales del propietario. |
| XIII. Desarrollo incremental | MVP funcional, incrementos independientes | **Pasa**. Las historias P1 (legal, móvil, SEO técnico, schema, seguridad) se entregan antes que las P2/P3. |

**Resultado**: sin violaciones que justificar. Los únicos bloqueos son dependencias externas
(aprobación de textos legales y comerciales, credenciales de analítica, perfiles oficiales y
accesos a infraestructura), que se registran en `research.md` y `quickstart.md`.

**Re-evaluación tras Phase 1**: se mantiene el resultado. El diseño no añade servicios, migraciones
ni dependencias de producción; la única dependencia de desarrollo añadida es Playwright para
verificar los viewports exigidos.

## Project Structure

### Documentation (this feature)

```text
specs/017-seo-geo-brand-authority/
├── spec.md              # Especificación (existente)
├── plan.md              # Este archivo
├── research.md          # Phase 0: decisiones técnicas y dependencias
├── data-model.md        # Phase 1: entidades, reglas y estados
├── quickstart.md        # Phase 1: guía de validación ejecutable
├── contracts/           # Phase 1: contratos de superficie pública
│   ├── public-routes.md
│   ├── metadata-and-schema.md
│   ├── content-files.md
│   ├── headers-and-caching.md
│   └── llms-txt.md
├── checklists/
│   └── requirements.md  # Existente
└── tasks.md             # Phase 2 (/speckit.tasks, no se crea aquí)
```

### Source Code (repository root)

```text
bootstrap/
└── app.go                        # Head defaults, middleware global, servicios

routes/
└── web.go                        # Rutas públicas nuevas + noindex en rutas privadas

handlers/public/
├── landing.go                    # Home, comercio y beneficio (se extiende)
├── leads.go                      # Formulario de demo (se preserva)
├── seo.go                        # robots.txt, sitemap.xml (se extiende)
├── content.go                    # Legales, FAQ, empresas, comercios, colaboradores
├── resources.go                  # Centro de recursos y artículos
└── llms.go                       # /llms.txt

services/site/
├── settings.go                   # Landing + flags de publicación/aprobación
├── seo.go                        # Registro de metadatos, canonical, sameAs
├── schema.go                     # Organization, WebSite, WebPage, SoftwareApplication, FAQPage
├── content.go                    # Carga y validación de contenido embebido
└── faq.go                        # Fuente única de preguntas y respuestas

resources/
├── content/
│   ├── legal/                    # Borradores y textos aprobados
│   └── recursos/                 # Artículos educativos
├── css/
│   └── app.css                   # Tokens y estilos públicos/compartidos
└── views/public/
    ├── layout.html               # Head, header y footer compartidos
    ├── home.html
    ├── merchant.html
    ├── benefit.html
    ├── page.html                 # Páginas de contenido
    ├── faq.html
    ├── resources/
    │   ├── index.html
    │   └── show.html
    └── partials/                 # Bloques reutilizables (CTA, FAQ, aviso legal)

middleware/
└── security_headers.go           # HSTS, Referrer-Policy, Permissions-Policy, CSP report-only

public/
├── images/og/nonify-og-1200x630.png
├── favicon.svg
└── icons/

docker/
├── nginx.conf                    # Dev: caché estática sin duplicar cabeceras
└── nginx.production.conf.template # Prod: www→apex, /cdn-cgi/, caché inmutable, HSTS en redirect

tests/
├── feature/
│   ├── seo_test.go               # Se extiende
│   ├── seo_content_test.go
│   ├── seo_security_headers_test.go
│   └── seo_schema_test.go
└── e2e/
    └── mobile-overflow.spec.ts   # Viewports 320/375/390
```

**Structure Decision**: Se mantiene el monolito modular existente. La superficie pública sigue el
patrón ya establecido de vistas server-side de Laravel Go (como `resources/views/public/home.html`)
en lugar de migrarla a Inertia, porque los rastreadores leen el HTML inicial y el paquete `head`
renderiza metadatos en servidor para ambos tipos de página. La lógica de contenido y metadatos se
aísla en `services/site`, los handlers permanecen delgados y las plantillas solo presentan. No se
añaden tablas: el contenido editorial vive en archivos versionados y las banderas de publicación en
el `SiteSetting` existente.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

Sin violaciones. Las decisiones que podrían parecer complejidad adicional se justifican así:

| Decisión | Por qué es necesaria | Alternativa simple descartada |
|---|---|---|
| Layout público compartido y migración de la landing a `app.css` | Evita duplicar CSS inline en cada página nueva y centraliza las correcciones de overflow móvil | Copiar el bloque `<style>` de 140 líneas en cada página: rompe la consistencia y multiplica los defectos móviles |
| Contenido editorial embebido con compuerta de aprobación | Permite versionar textos legales y comerciales sin publicar borradores y sin migración de base de datos | Guardar los textos en PostgreSQL: requiere migración y permite publicar contenido no aprobado desde el panel |
| Playwright como dependencia de desarrollo | Los criterios P1 exigen demostrar ausencia de overflow a 320/375/390 px; una inspección manual no es reproducible | Verificación manual: no es automatizable ni comparable entre ejecuciones |


## Ampliaciones e historial de decisiones (2026-12-17)

- **CI**: workflows `ci.yml` (backend, frontend, E2E Chromium+WebKit), `security.yml` y
  `lighthouse.yml` manual; acciones fijadas por SHA; PostgreSQL 18 en CI.
- **Documentos legales**: nueve borradores embebidos con compuerta doble `approved` + `published_pages`.
- **Precios**: `services/site/pricing.go` como fuente única; el frontend consume atributos `data-*`
  sin fallbacks con importes; fixture de vectores compartido con E2E.
- **Consentimiento**: gestor propio en `localStorage`; GA4 solo con bandera explícita y consentimiento;
  Consent Mode v2 básico.
- **Tipografías**: WOFF2 locales en `public/fonts/` (Inter 400/600/700, Space Grotesk 700; OFL);
  `font-display: optional`; preload selectivo; CSP `font-src 'self'`.
- **Publicación**: `services/site/publishing.go` resuelve disponibilidad, enlazabilidad e indexabilidad
  para sitemap, `llms.txt`, navegación y footer.
- **Canonical**: dominio oficial `https://nonify.app` independiente del Host recibido.
- **Política de IA**: búsqueda/consultas permitidas; tokens de entrenamiento bloqueados en robots.txt;
  no se presenta como control de seguridad.
- **CSP**: permanece Report-Only hasta validar staging; requisitos documentados en
  `docs/reviews/seo-csp-evaluation.md`.
- **LCP**: objetivo de la especificación ≤2,5 s; objetivo aspiracional posterior ≤1,8 s.
