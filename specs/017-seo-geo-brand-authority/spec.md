# Feature Specification: SEO, GEO, rendimiento web y autoridad de marca de Nonify

**Feature Branch**: `017-seo-geo-brand-authority`

**Created**: 2026-12-16

**Status**: Draft

**Input**: User description: "Nonify — SEO, GEO, Web Performance & Brand Authority. Transformar la presencia pública de Nonify (https://nonify.app), producto de Dployar para el mercado paraguayo, en una plataforma comercial confiable, accesible, segura, rastreable y optimizada para buscadores tradicionales y sistemas de IA, a partir de la auditoría SEO del 16 de diciembre de 2026 (Health Score 49/100)."

## Contexto y línea de base

Nonify es una plataforma B2B2C paraguaya de beneficios corporativos, fidelización y bienestar organizacional que conecta organizaciones, beneficiarios y comercios aliados. Esta especificación parte de la auditoría SEO del 16 de diciembre de 2026:

- Health Score: 49/100.
- Una sola URL indexable.
- Páginas legales inexistentes o con errores 404.
- Problemas de visualización móvil.
- Metadatos y datos estructurados incompletos.
- Inconsistencias en la identidad digital de Nonify.
- Arquitectura de contenido insuficiente.
- Métricas de posicionamiento y autoridad todavía no disponibles.
- Fecha objetivo de reevaluación: 15 de enero de 2027.

## Clarifications

### Session 2026-12-16

- Q: ¿Cómo se obtendrán los textos legales definitivos de /privacidad y /terminos? → A: Se redactan borradores y se publican únicamente después de la aprobación del propietario.
- Q: ¿Qué perfiles oficiales de Nonify existen y deben declararse (y usarse en sameAs)? → A: Solo los perfiles verificados; si no hay ninguno verificado, no se declara ni se usa sameAs.
- Q: ¿Quién proporcionará las credenciales de Search Console, Bing Webmaster Tools y GA4? → A: El propietario las provee durante la implementación.
- Q: ¿Qué condiciones comerciales pueden publicarse en la FAQ y en las páginas comerciales? → A: Se publican los valores vigentes de la constitución (prueba de 30 días, mínimo mensual de Gs. 150.000 con 15 colaboradores incluidos, Gs. 10.000 por colaborador adicional y 10% de descuento por pago anual).
- Q: ¿Quién redacta y aprueba el contenido de las páginas comerciales y de los artículos de recursos? → A: El equipo implementador redacta borradores y el propietario los aprueba antes de publicar.

## Alcance y exclusiones

### Superficies involucradas

- `nonify.app`: sitio público y comercial.
- `www.nonify.app`: consistencia de redirecciones y canonicalización.
- `app.nonify.app`: aplicación y rutas de autenticación.
- `dployar.com/proyectos/nonify`: referencia corporativa del producto.
- Infraestructura de publicación, caché y distribución.
- Herramientas de indexación, analítica y monitoreo.
- Perfiles oficiales y fuentes externas autorizadas.

### Exclusiones

- No se reconstruye el núcleo funcional de Nonify.
- No se modifican las reglas de negocio existentes.
- No se altera el sistema multiempresa.
- No se comprometen OAuth, MCP, autenticación ni autorización.
- No se modifica la base de datos salvo necesidad justificada y aprobada.
- No se publican textos legales, precios, testimonios ni funcionalidades sin aprobación.
- No se ejecutan cambios de infraestructura externa, despliegues ni publicaciones sin autorización explícita.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Confianza, privacidad y cumplimiento (Priority: P1)

Como visitante o representante de una organización, quiero conocer las condiciones legales y el tratamiento de mis datos antes de solicitar una demostración o utilizar Nonify.

**Why this priority**: Sin páginas legales accesibles no existe confianza comercial ni cumplimiento mínimo, y es un bloqueo para cualquier conversión seria.

**Independent Test**: Acceder públicamente a `/privacidad` y `/terminos`, comprobar HTTP 200, enlaces del footer y nota de privacidad junto al formulario de demostración, y verificar que el formulario sigue enviando correctamente.

**Acceptance Scenarios**:

1. **Given** un visitante anónimo, **When** solicita `/privacidad`, **Then** recibe HTTP 200 con una página legible que describe el tratamiento de datos.
2. **Given** un visitante anónimo, **When** solicita `/terminos`, **Then** recibe HTTP 200 con una página legible de condiciones de uso.
3. **Given** cualquier página pública, **When** se inspecciona el footer, **Then** los enlaces a privacidad y términos resuelven a HTTP 200 sin redirecciones rotas.
4. **Given** el formulario de demostración, **When** el visitante lo completa, **Then** el envío funciona igual que antes y junto al formulario se informa sobre privacidad.
5. **Given** que no existe texto legal aprobado, **When** se prepara la publicación, **Then** no se publican declaraciones legales o de cumplimiento inventadas.

---

### User Story 2 - Experiencia móvil sin errores (Priority: P1)

Como visitante desde un dispositivo móvil, quiero navegar por Nonify sin desplazamientos horizontales involuntarios, elementos recortados o dificultades para interactuar con los formularios.

**Why this priority**: La mayoría del tráfico y de las conversiones ocurre en móvil; el overflow rompe la percepción de calidad y la usabilidad.

**Independent Test**: Cargar las páginas públicas en viewports de 320, 375 y 390 px y comprobar `documentElement.scrollWidth <= window.innerWidth`, ausencia de recortes y formularios operables.

**Acceptance Scenarios**:

1. **Given** un viewport de 320 px, **When** se carga una página pública, **Then** no existe scroll horizontal.
2. **Given** un viewport de 375 px, **When** se recorre el hero, las tarjetas y los CTA, **Then** todos los elementos son visibles completos.
3. **Given** un viewport de 390 px, **When** se usa el formulario, **Then** todos los campos y el botón son accesibles y operables.
4. **Given** un viewport de tablet o escritorio, **When** se carga la misma página, **Then** no hay regresiones visuales respecto del estado actual.

---

### User Story 3 - SEO técnico y metadatos (Priority: P1)

Como motor de búsqueda, quiero identificar correctamente el propósito, contenido y URL oficial de cada página pública de Nonify.

**Why this priority**: Sin metadatos, canonicalización y sitemap correctos, el contenido no puede indexarse ni competir.

**Independent Test**: Rastrear el sitio público y verificar títulos y descripciones únicos, canonical, sitemap, robots.txt, Open Graph, Twitter Cards, imagen social 1200×630, favicons, 404 reales y `noindex` en rutas privadas.

**Acceptance Scenarios**:

1. **Given** una página pública objetivo, **When** se inspecciona su `<head>`, **Then** tiene title, meta description, canonical, Open Graph y Twitter Card propios.
2. **Given** el homepage, **When** se mide el title y la descripción, **Then** el title tiene 57 caracteres y la descripción 146, según los metadatos aprobados.
3. **Given** una URL pública indexable, **When** se consulta el sitemap, **Then** la URL aparece en él.
4. **Given** una ruta inexistente, **When** se solicita, **Then** responde HTTP 404 real, no una redirección ni un soft 404 con HTTP 200.
5. **Given** una ruta de autenticación o privada, **When** se inspecciona, **Then** incluye directivas `noindex`.
6. **Given** robots.txt, **When** se evalúa, **Then** permite a los buscadores rastrear las páginas que deben ser descubiertas para leer sus directivas `noindex`.
7. **Given** la imagen social, **When** se solicita, **Then** responde HTTP 200 y mide 1200×630 px.

---

### User Story 4 - Datos estructurados y entidad digital (Priority: P1)

Como motor de búsqueda o asistente de inteligencia artificial, quiero comprender qué es Nonify, quién lo desarrolla, a quién está dirigido y cuál es su sitio oficial.

**Why this priority**: La entidad digital correcta es la base de la comprensión semántica por buscadores y asistentes.

**Independent Test**: Validar el JSON-LD público en Schema Markup Validator y comprobar que Organization, WebSite y SoftwareApplication describen a Nonify y su relación con Dployar sin propiedades inventadas.

**Acceptance Scenarios**:

1. **Given** el HTML público, **When** se valida el JSON-LD, **Then** no hay errores y las entidades Organization, WebSite y SoftwareApplication son coherentes.
2. **Given** la entidad Nonify, **When** se inspecciona, **Then** incluye nombre, descripción, URL, logotipo y categoría verificables.
3. **Given** la relación con Dployar, **When** se inspecciona, **Then** es explícita y no contradictoria.
4. **Given** un perfil oficial no verificado, **When** se prepara `sameAs`, **Then** no se incluye.
5. **Given** los datos estructurados, **When** se comparan con el contenido visible, **Then** no hay contradicciones ni precios, valoraciones o testimonios inventados.

---

### User Story 5 - Seguridad de la superficie pública (Priority: P1)

Como visitante, quiero acceder a Nonify mediante una conexión segura y confiable, sin comprometer mis datos ni la funcionalidad de la plataforma.

**Why this priority**: Los encabezados de seguridad y la coherencia de redirecciones protegen a los usuarios y sostienen la confianza comercial.

**Independent Test**: Inspeccionar las respuestas HTTP públicas y verificar HSTS, Referrer-Policy y Permissions-Policy; probar autenticación, sesiones y formularios; comprobar `/cdn-cgi/*` y las solicitudes RUM de Cloudflare.

**Acceptance Scenarios**:

1. **Given** una respuesta HTTPS pública, **When** se inspeccionan los encabezados, **Then** incluye Strict-Transport-Security con `max-age` mínimo de 31536000.
2. **Given** cualquier respuesta pública, **When** se inspecciona, **Then** incluye Referrer-Policy y Permissions-Policy.
3. **Given** una solicitud a `/cdn-cgi/*`, **When** se procesa, **Then** no se aplica una redirección incompatible.
4. **Given** Cloudflare RUM habilitado, **When** se realizan sus solicitudes, **Then** no se producen errores CORS.
5. **Given** un usuario autenticado, **When** inicia y cierra sesión y envía un formulario, **Then** no hay regresiones.
6. **Given** una propuesta de `includeSubDomains`, **When** no se ha verificado HTTPS en todos los subdominios afectados, **Then** no se habilita.

---

### User Story 6 - Arquitectura comercial por audiencia (Priority: P2)

Como potencial usuario de Nonify, quiero encontrar información específica según mi relación con la plataforma.

**Why this priority**: Segmentar el mensaje por audiencia multiplica las páginas indexables útiles y la conversión.

**Independent Test**: Solicitar `/empresas`, `/comercios` y `/colaboradores`, comprobar HTTP 200, metadatos y H1 propios, ≥600 palabras útiles, CTA por audiencia, enlaces desde navegación o footer y presencia en el sitemap.

**Acceptance Scenarios**:

1. **Given** un visitante interesado en su empresa, **When** abre `/empresas`, **Then** comprende la gestión de beneficios corporativos, el bienestar, la fidelización y el CTA de demostración.
2. **Given** un comercio, **When** abre `/comercios`, **Then** comprende la propuesta de valor, la afiliación aprobada, las capacidades reales y el canal de contacto comercial.
3. **Given** un beneficiario, **When** abre `/colaboradores`, **Then** comprende qué es Nonify, cómo acceder y usar los beneficios, las condiciones de acceso y las preguntas frecuentes.
4. **Given** cada una de las tres páginas, **When** se inspecciona, **Then** tiene title, meta description, H1, canonical, ≥600 palabras, CTA propio y aparece en el sitemap.

---

### User Story 7 - Rendimiento y Core Web Vitals (Priority: P2)

Como visitante, quiero que Nonify cargue rápidamente incluso desde dispositivos móviles y conexiones limitadas.

**Why this priority**: El rendimiento afecta directamente el posicionamiento, la conversión y la experiencia móvil.

**Independent Test**: Medir antes y después con la misma metodología (laboratorio y campo cuando existan datos), verificar una sola carga de tipografías y la política de caché de recursos versionados.

**Acceptance Scenarios**:

1. **Given** una página pública, **When** se inspeccionan las fuentes de tipografía cargadas, **Then** existe una única estrategia de carga, sin duplicados.
2. **Given** un recurso estático con hash, **When** se inspecciona la respuesta, **Then** usa caché pública e immutable con `max-age` 31536000.
3. **Given** una medición de laboratorio, **When** se ejecuta antes y después, **Then** ambos resultados quedan documentados y son comparables.
4. **Given** una respuesta privada o sensible, **When** se inspecciona la caché, **Then** no se almacena en cachés públicas.
5. **Given** los objetivos de LCP, INP y CLS, **When** se miden, **Then** se reportan por separado laboratorio y campo, y las metas se declaran como objetivos sujetos a medición.

---

### User Story 8 - Confianza comercial y conversión (Priority: P2)

Como responsable de Recursos Humanos, gerente o propietario de una empresa, quiero contar con información verificable antes de evaluar Nonify.

**Why this priority**: La conversión B2B depende de evidencia creíble, no de promesas.

**Independent Test**: Revisar identidad corporativa, canales de contacto, seguridad y tratamiento de datos, capturas reales, ausencia de placeholders y FAQ consistente con las condiciones aprobadas; probar formularios y CTA.

**Acceptance Scenarios**:

1. **Given** una página comercial, **When** se revisa, **Then** muestra identidad corporativa y canales oficiales verificables.
2. **Given** que no existen testimonios autorizados, **When** se revisa la página, **Then** no aparecen testimonios, clientes ni alianzas ficticias.
3. **Given** una sección comercial vacía o placeholder, **When** se revisa, **Then** está eliminada u oculta.
4. **Given** una FAQ, **When** se revisa, **Then** sus respuestas coinciden con las condiciones comerciales aprobadas y no presentan funcionalidades futuras como disponibles.
5. **Given** un CTA o formulario, **When** se utiliza, **Then** funciona correctamente.

---

### User Story 9 - GEO, AEO y descubrimiento mediante IA (Priority: P2)

Como usuario de un asistente de inteligencia artificial, quiero obtener información precisa y verificable sobre Nonify cuando investigo soluciones de beneficios corporativos en Paraguay.

**Why this priority**: Los asistentes de IA son un canal creciente de descubrimiento y comparación.

**Independent Test**: Solicitar `/llms.txt` (HTTP 200, `text/plain`), validar sus enlaces, y comprobar que las definiciones, FAQ y datos estructurados coinciden con el contenido público.

**Acceptance Scenarios**:

1. **Given** un cliente automatizado, **When** solicita `/llms.txt`, **Then** recibe HTTP 200 con `Content-Type: text/plain` e información factual verificable.
2. **Given** los enlaces de `/llms.txt`, **When** se solicitan, **Then** todos son válidos.
3. **Given** una FAQ visible, **When** se publica FAQPage JSON-LD, **Then** el marcado corresponde exactamente al contenido visible.
4. **Given** la relación Nonify–Dployar, **When** se describe en cualquier superficie pública o de IA, **Then** no hay contradicciones.
5. **Given** información privada, credenciales o documentación interna, **When** se prepara `llms.txt` o schema, **Then** no se expone.

---

### User Story 10 - Centro de recursos y autoridad temática (Priority: P3)

Como responsable de una organización paraguaya, quiero encontrar contenido educativo que me ayude a comprender e implementar programas de beneficios.

**Why this priority**: El contenido educativo construye autoridad temática y enlaza hacia las páginas comerciales, pero depende de que la base técnica esté resuelta.

**Independent Test**: Solicitar `/recursos`, comprobar al menos tres artículos con URL, metadatos y encabezados únicos, presencia en el sitemap y enlaces a páginas comerciales.

**Acceptance Scenarios**:

1. **Given** un lector interesado, **When** abre `/recursos`, **Then** encuentra los artículos publicados con títulos y descripciones claras.
2. **Given** al menos tres artículos publicados, **When** se inspecciona cada uno, **Then** tiene URL propia, metadatos y encabezados únicos.
3. **Given** cada artículo, **When** se revisa el sitemap, **Then** está incluido.
4. **Given** un artículo sobre beneficios corporativos, **When** se lee, **Then** enlaza a la página comercial correspondiente y tiene un CTA relacionado.
5. **Given** el contenido, **When** se revisa, **Then** es original en español, útil, verificable y no engañoso, orientado a Paraguay.

---

### User Story 11 - Autoridad externa y consistencia de marca (Priority: P3)

Como potencial cliente que investiga Nonify fuera de su sitio oficial, quiero encontrar información consistente y actualizada.

**Why this priority**: La autoridad externa y la coherencia de marca amplifican el SEO y la confianza, pero dependen de acciones externas autorizadas.

**Independent Test**: Revisar `dployar.com/proyectos/nonify`, los perfiles declarados y el enlace oficial; documentar oportunidades externas y menciones efectivamente obtenidas.

**Acceptance Scenarios**:

1. **Given** la página de Dployar, **When** se revisa, **Then** presenta el posicionamiento actual de Nonify sin referencias al posicionamiento anterior.
2. **Given** un enlace oficial desde Dployar, **When** se solicita, **Then** dirige a `https://nonify.app/`.
3. **Given** un perfil social declarado, **When** se verifica, **Then** es auténtico; si no existe o no se verifica, no se declara.
4. **Given** las oportunidades externas identificadas, **When** se reporta, **Then** se distingue entre oportunidad y mención efectivamente obtenida.

---

### User Story 12 - Analítica, indexación y monitoreo (Priority: P3)

Como propietario de Nonify, quiero medir la evolución del posicionamiento y rendimiento comercial para tomar decisiones basadas en datos.

**Why this priority**: Sin medición no se puede comprobar el impacto ni corregir el rumbo, pero requiere accesos externos.

**Independent Test**: Verificar propiedades autorizadas, sitemap enviado, eventos comerciales medibles y ausencia de datos personales innecesarios; comprobar que las métricas no disponibles quedan en `null`.

**Acceptance Scenarios**:

1. **Given** credenciales autorizadas, **When** se configura Search Console, Bing Webmaster Tools y GA4, **Then** las propiedades quedan verificadas y el sitemap enviado.
2. **Given** el tráfico orgánico, **When** se consulta la analítica, **Then** se registran impresiones, clics, CTR y páginas indexadas.
3. **Given** una solicitud de demostración o contacto comercial, **When** ocurre, **Then** es medible como evento comercial.
4. **Given** una métrica sin fuente disponible, **When** se reporta, **Then** permanece en `null` y no se inventa.
5. **Given** la recolección de datos, **When** se revisa, **Then** respeta privacidad y consentimiento y no transmite datos personales innecesarios.

---

### User Story 13 - Reevaluación y prevención de regresiones (Priority: P3)

Como propietario del producto, quiero comparar el estado posterior a la implementación con la auditoría original para comprobar mejoras reales.

**Why this priority**: Cierra el ciclo y garantiza que las mejoras se midan con la misma metodología, sin fabricar resultados.

**Independent Test**: Repetir las seis consultas de descubrimiento y las dimensiones auditadas el 15 de enero de 2027, comparar contra la línea de base y registrar explícitamente lo que aún no está desplegado.

**Acceptance Scenarios**:

1. **Given** la fecha de reevaluación, **When** se repiten las seis consultas, **Then** sus resultados quedan registrados con fecha y metodología.
2. **Given** la auditoría original, **When** se repite con la misma metodología, **Then** el Health Score resultante se compara con 49/100.
3. **Given** una tarea estratégica aún no desplegada, **When** se informa la reevaluación, **Then** se identifica expresamente como pendiente.
4. **Given** una métrica externa (posicionamiento, backlinks, citaciones de IA), **When** se reporta, **Then** se presenta como indicador externo y no como resultado garantizado.

---

### Edge Cases

- Textos legales pendientes de aprobación: las páginas no publican declaraciones sin aprobación; se registra la dependencia.
- Precios comerciales no definidos: no se publican importes no aprobados (la constitución fija el modelo comercial vigente como referencia).
- Ausencia de testimonios o clientes autorizados: no se muestran testimonios ni logotipos.
- Ausencia de comercios aliados publicados: no se listan comercios inexistentes.
- Credenciales de analítica no disponibles: las métricas quedan en `null` y se documenta la dependencia.
- Perfiles sociales inexistentes o no verificados: no se declaran ni se incluyen en `sameAs`.
- Rutas inexistentes: responden HTTP 404 real.
- Redirecciones entre dominio principal y subdominios: se canonicaliza a un único host y esquema.
- Fallos de recursos estáticos: se detectan y corrigen; la imagen social debe responder HTTP 200.
- Navegación en pantallas reducidas: sin overflow a 320, 375 y 390 px.
- Formularios con sesiones o tokens expirados: muestran un error comprensible sin romper la página y no debilitan CSRF.
- Contenido privado accidentalmente indexable: se corrige con `noindex` y control de acceso.
- Conflictos entre caché pública y contenido dinámico: lo privado o sensible nunca se cachea públicamente.
- Información histórica contradictoria en fuentes externas: se actualiza la fuente autorizada y se documenta.
- Core Web Vitals insuficientes por falta de tráfico: se reportan solo datos de laboratorio, indicándolo.
- Falta de acceso a infraestructura o servicios externos: se registra como dependencia y no se simula.

## Requirements *(mandatory)*

### Functional Requirements

#### Legal, privacidad y confianza

- **FR-001**: El sitio público MUST publicar `/privacidad` con HTTP 200 una vez aprobado el texto legal; mientras no lo esté, la ruta MUST responder 404 y registrar la dependencia.
- **FR-002**: El sitio público MUST publicar `/terminos` con HTTP 200 una vez aprobado el texto legal; mientras no lo esté, la ruta MUST responder 404 y registrar la dependencia.
- **FR-003**: El footer de las páginas públicas MUST enlazar a `/privacidad` y `/terminos` sin enlaces rotos.
- **FR-004**: El formulario de demostración MUST mostrar información de privacidad junto a él y MUST conservar su funcionamiento.
- **FR-005**: Las páginas legales y de contacto MUST mostrar información corporativa y canales de contacto verificables.
- **FR-006**: Las páginas legales MUST usar exclusivamente textos aprobados por el propietario; se podrán redactar borradores, pero MUST NOT publicarse hasta contar con su aprobación.

#### Experiencia móvil

- **FR-007**: Las páginas públicas MUST evitar el overflow horizontal en viewports de 320, 375 y 390 px, cumpliendo `documentElement.scrollWidth <= window.innerWidth`.
- **FR-008**: Hero, tarjetas, textos y CTA MUST visualizarse completos en móvil.
- **FR-009**: La navegación y los formularios MUST ser funcionales en móvil.
- **FR-010**: Los cambios móviles MUST preservar la identidad visual y no introducir regresiones en tablet ni escritorio.

#### SEO técnico y metadatos

- **FR-011**: Cada página pública objetivo MUST tener un title único y descriptivo.
- **FR-012**: Cada página pública objetivo MUST tener una meta description única.
- **FR-013**: Los metadatos MUST usar los valores aprobados de `04-titles-and-descriptions.csv` cuando existan.
- **FR-014**: El homepage MUST usar un title de 57 caracteres y una meta description de 146 caracteres, según la auditoría.
- **FR-015**: Cada página pública MUST declarar una URL canónica consistente (host y esquema únicos).
- **FR-016**: Cada página pública MUST mantener una jerarquía semántica de encabezados con un único H1 descriptivo.
- **FR-017**: El sitio MUST publicar un sitemap XML actualizado que incluya todas las URLs públicas indexables.
- **FR-018**: El sitio MUST publicar un robots.txt coherente con la política de indexación.
- **FR-019**: El robots.txt MUST permitir el rastreo necesario para que los buscadores lean las directivas `noindex` donde corresponda.
- **FR-020**: Cada página pública MUST incluir Open Graph completo.
- **FR-021**: Cada página pública MUST incluir Twitter Cards.
- **FR-022**: El sitio MUST disponer de una imagen social de 1200×630 px que responda HTTP 200.
- **FR-023**: El sitio MUST incluir favicons e iconos de marca.
- **FR-024**: Las respuestas HTTP MUST reflejar el estado real de cada recurso.
- **FR-025**: Las rutas inexistentes MUST devolver HTTP 404 real, sin redirecciones engañosas ni soft 404.
- **FR-026**: Las páginas privadas y de autenticación MUST incluir directivas `noindex`.

#### Datos estructurados y entidad digital

- **FR-027**: Las páginas públicas MUST incluir datos estructurados JSON-LD.
- **FR-028**: Los datos estructurados MUST representar Organization, WebSite y SoftwareApplication según corresponda.
- **FR-029**: Los datos estructurados MUST establecer una relación verificable y no contradictoria entre Nonify y Dployar.
- **FR-030**: La entidad de producto MUST identificar nombre, descripción, URL, logotipo y categoría verificables.
- **FR-031**: `sameAs` MUST incluir únicamente perfiles oficiales verificados; si no existe ninguno verificado, `sameAs` MUST omitirse.
- **FR-032**: Los datos estructurados MUST NOT incluir precios, valoraciones, testimonios ni atributos comerciales sin respaldo.
- **FR-033**: Los datos estructurados MUST ser consistentes con el contenido visible.
- **FR-034**: Los datos estructurados MUST validarse sin errores en Schema Markup Validator.

#### Seguridad de la superficie pública

- **FR-035**: Las respuestas HTTPS MUST incluir Strict-Transport-Security con `max-age` mínimo de 31536000.
- **FR-036**: Las respuestas públicas MUST incluir Referrer-Policy.
- **FR-037**: Las respuestas públicas MUST incluir Permissions-Policy.
- **FR-038**: Se MUST evaluar una Content Security Policy compatible con las funcionalidades existentes antes de aplicarla.
- **FR-039**: `includeSubDomains` MUST NOT habilitarse hasta verificar HTTPS en todos los subdominios afectados.
- **FR-040**: Las solicitudes a `/cdn-cgi/*` MUST quedar excluidas de redirecciones incompatibles.
- **FR-041**: El sitio MUST evitar errores CORS en las solicitudes RUM de Cloudflare habilitadas.
- **FR-042**: Los recursos internos MUST resolverse correctamente.
- **FR-043**: Los cambios de seguridad MUST NOT debilitar controles existentes ni romper autenticación, sesiones, CSRF o formularios.

#### Arquitectura comercial

- **FR-044**: El sitio MUST publicar `/empresas` con HTTP 200 y contenido dirigido a empresas, cooperativas, asociaciones y organizaciones.
- **FR-045**: El sitio MUST publicar `/comercios` con HTTP 200 y contenido dirigido a establecimientos interesados en ofrecer beneficios.
- **FR-046**: El sitio MUST publicar `/colaboradores` con HTTP 200 y contenido dirigido a beneficiarios finales.
- **FR-047**: Cada una de las tres páginas MUST tener title, meta description, H1 y canonical propios.
- **FR-048**: Cada una de las tres páginas MUST incluir al menos 600 palabras de contenido útil y original.
- **FR-049**: Cada una de las tres páginas MUST estar enlazada desde la navegación o el footer.
- **FR-050**: Cada una de las tres páginas MUST tener un CTA específico para su audiencia.
- **FR-051**: Cada una de las tres páginas MUST aparecer en el sitemap.
- **FR-052**: Las páginas comerciales MUST NOT duplicar contenido ni afirmar capacidades comerciales sin aprobación; el contenido se redacta como borrador y se publica solo tras la aprobación del propietario.
- **FR-053**: `/empresas` MUST comunicar beneficios para empleados, socios y clientes, bienestar organizacional, fidelización, funcionamiento y solicitud de demostración.
- **FR-054**: `/comercios` MUST comunicar propuesta de valor, captación y fidelización, participación, requisitos de afiliación aprobados, capacidades reales y canal de contacto comercial.
- **FR-055**: `/colaboradores` MUST comunicar qué es Nonify, cómo acceder, cómo usar la plataforma, condiciones de acceso y preguntas frecuentes.

#### Rendimiento

- **FR-056**: El sitio MUST cargar las tipografías mediante una única estrategia, sin cargas duplicadas.
- **FR-057**: Las imágenes y recursos estáticos MUST optimizarse.
- **FR-058**: El sitio MUST evitar desplazamientos visuales durante la carga.
- **FR-059**: Los recursos estáticos versionados con hash MUST servirse con caché pública e immutable y `max-age` 31536000.
- **FR-060**: Las respuestas privadas o sensibles MUST NOT almacenarse en cachés públicas.
- **FR-061**: Se MUST documentar una medición comparable antes y después de las optimizaciones.
- **FR-062**: Las optimizaciones de rendimiento MUST preservar formularios, sesiones, CSRF y seguridad.

#### Confianza comercial

- **FR-063**: Las páginas comerciales MUST mostrar una identidad corporativa verificable y canales oficiales de contacto.
- **FR-064**: Las páginas comerciales MUST informar sobre seguridad y tratamiento de datos.
- **FR-065**: Las páginas comerciales MUST usar capturas reales del producto cuando se muestren capturas.
- **FR-066**: Testimonios, casos de éxito y logotipos MUST publicarse únicamente con permisos.
- **FR-067**: Las secciones vacías o placeholders comerciales MUST eliminarse u ocultarse.
- **FR-068**: El sitio MUST incorporar preguntas frecuentes sobre funcionamiento, precios, pruebas, afiliación, puntos y acceso, usando los valores comerciales vigentes de la constitución (prueba de 30 días, mínimo mensual de Gs. 150.000 con 15 colaboradores incluidos, Gs. 10.000 por colaborador adicional y 10% por pago anual anticipado) sin presentar condiciones distintas a las aprobadas.
- **FR-069**: El contenido comercial MUST coincidir con las capacidades reales del producto y no presentar funcionalidades futuras como disponibles.

#### GEO y AEO

- **FR-070**: El sitio MUST publicar `/llms.txt` con HTTP 200 y `Content-Type: text/plain`.
- **FR-071**: `/llms.txt` MUST contener información factual del producto y enlaces válidos.
- **FR-072**: El sitio MUST ofrecer contenido público legible por sistemas automatizados, con definiciones claras y respuestas directas a preguntas frecuentes.
- **FR-073**: El sitio MUST mantener consistencia semántica entre páginas públicas.
- **FR-074**: El sitio MUST identificar claramente la relación entre Nonify y Dployar.
- **FR-075**: FAQPage JSON-LD MUST incorporarse únicamente cuando corresponda al contenido visible.
- **FR-076**: El sitio MUST diferenciar las políticas de rastreo, indexación y uso de contenido por sistemas de IA.
- **FR-077**: `/llms.txt` y los metadatos MUST NOT exponer información privada, credenciales ni documentación interna.

#### Centro de recursos

- **FR-078**: El sitio MUST publicar un centro de recursos en `/recursos`.
- **FR-079**: El centro de recursos MUST publicar al menos tres artículos educativos originales en español, redactados como borradores y aprobados por el propietario antes de publicar.
- **FR-080**: Cada artículo MUST tener una URL propia, metadatos y encabezados únicos.
- **FR-081**: Cada artículo MUST estar incluido en el sitemap.
- **FR-082**: Cada artículo MUST enlazar a las páginas comerciales correspondientes y ofrecer un CTA relacionado.
- **FR-083**: El contenido de recursos MUST estar orientado al mercado paraguayo y ser útil, verificable y no engañoso.

#### Autoridad externa y consistencia de marca

- **FR-084**: La página `dployar.com/proyectos/nonify` MUST actualizarse para presentar el posicionamiento actual.
- **FR-085**: Las referencias al posicionamiento histórico anterior MUST eliminarse de las fuentes controladas.
- **FR-086**: Los perfiles oficiales declarados MUST ser auténticos y consistentes en nombre, descripción, contacto y URL.
- **FR-087**: El enlace oficial desde Dployar MUST dirigir a `https://nonify.app/`.
- **FR-088**: El proyecto MUST documentar oportunidades externas y menciones efectivamente obtenidas por separado.

#### Analítica y monitoreo

- **FR-089**: El proyecto MUST verificar Google Search Console y Bing Webmaster Tools cuando existan credenciales autorizadas.
- **FR-090**: El proyecto MUST configurar GA4 cuando existan credenciales autorizadas.
- **FR-091**: El proyecto MUST enviar el sitemap a los buscadores autorizados.
- **FR-092**: El proyecto MUST medir impresiones, clics, CTR y páginas indexadas cuando los datos estén disponibles.
- **FR-093**: El proyecto MUST medir solicitudes de demostración y contactos comerciales como eventos.
- **FR-094**: El proyecto MUST monitorear Core Web Vitals.
- **FR-095**: El proyecto MUST registrar una línea de base de backlinks y palabras clave cuando existan fuentes disponibles.
- **FR-096**: La analítica MUST respetar las políticas de privacidad y consentimiento aplicables y no transmitir datos personales innecesarios.
- **FR-097**: Las métricas no disponibles MUST registrarse como `null`, sin valores inventados.

#### Reevaluación

- **FR-098**: El proyecto MUST repetir las seis consultas de descubrimiento definidas en el contexto.
- **FR-099**: El proyecto MUST reevaluar Health Score, páginas indexables, enlaces rotos, datos estructurados, metadatos, móvil, seguridad HTTP, rendimiento, sitemap/robots, descubrimiento por IA, consistencia de marca y métricas orgánicas disponibles.
- **FR-100**: El proyecto MUST identificar expresamente las tareas estratégicas que aún no estén desplegadas en la fecha de reevaluación.
- **FR-101**: El proyecto MUST presentar posicionamiento, indexación efectiva, backlinks y citaciones de IA como indicadores externos, no como resultados garantizados.

### Non-Functional Requirements

- **NFR-001**: Preservar la arquitectura existente del producto.
- **NFR-002**: No introducir regresiones funcionales.
- **NFR-003**: Mantener la identidad visual aprobada de Nonify.
- **NFR-004**: Garantizar compatibilidad móvil y de escritorio.
- **NFR-005**: Tomar WCAG 2.2 AA como objetivo de accesibilidad.
- **NFR-006**: Preservar privacidad, seguridad y aislamiento multiempresa.
- **NFR-007**: Mantener el contenido público rastreable sin autenticación.
- **NFR-008**: No exponer información privada mediante sitemap, metadatos, schema o `llms.txt`.
- **NFR-009**: Mantener trazabilidad de los cambios y resultados de validación.
- **NFR-010**: Garantizar que las optimizaciones de rendimiento no comprometan seguridad ni consistencia de datos.
- **NFR-011**: Preservar autenticación, autorización, API y MCP existentes.
- **NFR-012**: Mantener el contenido en español, orientado al mercado paraguayo.

### Security & Privacy Requirements

- **SPR-001**: Toda la superficie pública MUST servirse por HTTPS con HSTS según FR-035.
- **SPR-002**: Las cookies y sesiones MUST conservar sus atributos seguros existentes (`Secure`, `HttpOnly`, `SameSite`).
- **SPR-003**: Los formularios MUST conservar la protección CSRF y MUST NOT exponer tokens en URLs ni logs.
- **SPR-004**: Los datos personales enviados en formularios MUST limitarse a lo necesario para la solicitud comercial.
- **SPR-005**: Ningún dato personal MUST aparecer en metadatos, JSON-LD, sitemap, `llms.txt` o códigos QR.
- **SPR-006**: Las rutas privadas, de autenticación y de API MUST NOT indexarse.
- **SPR-007**: Las respuestas autenticadas o con datos personales MUST NOT cachearse en cachés públicas.
- **SPR-008**: Los cambios MUST NOT debilitar CSP, CORS, CSRF, rate limiting ni controles de acceso existentes.
- **SPR-009**: Los textos legales MUST reflejar el tratamiento real de datos y MUST contar con aprobación del propietario.

### Key Entities

- **Nonify**: Producto y entidad digital; nombre, descripción, URL oficial, logotipo y categoría.
- **Dployar**: Empresa desarrolladora; relación verificable con Nonify.
- **Organización / Empresa**: Cliente B2B que ofrece beneficios a sus personas.
- **Comercio aliado**: Establecimiento que ofrece beneficios.
- **Beneficiario / Colaborador**: Persona que recibe y usa beneficios.
- **Beneficio**: Descuento o ventaja ofrecida.
- **Página comercial**: Superficie pública por audiencia (`/empresas`, `/comercios`, `/colaboradores`).
- **Recurso educativo**: Artículo del centro de recursos.
- **Pregunta frecuente**: Contenido visible y, cuando corresponda, FAQPage.
- **Solicitud de demostración / Contacto comercial**: Conversión medida.
- **Perfil oficial**: Presencia externa verificada; candidata a `sameAs`.
- **Evidencia comercial**: Testimonios, capturas o logotipos autorizados.
- **Métrica SEO**: Impresiones, clics, CTR, indexación, CWV, backlinks, palabras clave.
- **Resultado de auditoría**: Estado medido y comparable frente a la línea de base.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Las páginas legales `/privacidad` y `/terminos` devuelven HTTP 200.
- **SC-002**: Cero enlaces internos rotos, excluyendo artefactos documentados de Cloudflare.
- **SC-003**: Cero errores de overflow horizontal en 320, 375 y 390 px.
- **SC-004**: El 100% de las páginas públicas objetivo tiene metadatos únicos.
- **SC-005**: Cero errores de validación de datos estructurados.
- **SC-006**: Al menos cinco URLs públicas útiles e indexables en la primera etapa de expansión.
- **SC-007**: Las tres páginas comerciales por audiencia están publicadas.
- **SC-008**: Al menos tres recursos educativos están publicados.
- **SC-009**: Los encabezados de seguridad requeridos están presentes.
- **SC-010**: No existen regresiones de autenticación, formularios o seguridad.
- **SC-011**: Los recursos estáticos versionados usan políticas de caché adecuadas.
- **SC-012**: No existen cargas duplicadas de fuentes.
- **SC-013**: Las rutas privadas y de autenticación no son indexables.
- **SC-014**: `llms.txt` está disponible y contiene información verificable.
- **SC-015**: La identidad de Nonify es consistente con Dployar.
- **SC-016**: Se documentan métricas de rendimiento antes y después.
- **SC-017**: El Health Score supera la línea de base de 49/100 usando la misma metodología de auditoría.
- **SC-018**: Se ejecutan nuevamente las seis consultas de descubrimiento.
- **SC-019**: Se registran las métricas orgánicas reales cuando existan credenciales.
- **SC-020**: Cero hallazgos críticos de regresión atribuibles a esta feature.

### Objetivos de rendimiento sujetos a medición

- LCP ≤ 2,5 s.
- INP ≤ 200 ms.
- CLS ≤ 0,1.

Se reportan por separado resultados de laboratorio y métricas reales de campo.

## Assumptions

- El producto ya tiene un sitio público y una aplicación existentes que se preservan.
- `04-titles-and-descriptions.csv`, `FULL-AUDIT-REPORT.md` y `fixes/03-robots-or-llms.txt` estarán disponibles o se registrará su ausencia.
- La constitución vigente define el modelo comercial (prueba de 30 días, mínimo mensual, descuento anual), que se publica en la FAQ según la aclaración del 2026-12-16.
- Los textos legales se redactan como borradores y se publican únicamente tras la aprobación del propietario.
- Las credenciales de Search Console, Bing y GA4 serán provistas por el propietario cuando estén disponibles.
- Los perfiles oficiales serán confirmados antes de declararse o incluirse en `sameAs`.
- La fecha de reevaluación es el 15 de enero de 2027 y es un checkpoint intermedio.
- Las acciones sobre infraestructura externa, cuentas, merges, push y despliegues requieren autorización explícita.

## Dependencies and External Sources

- Código y documentación actual de Nonify; README del producto.
- Auditoría SEO del 16 de diciembre de 2026.
- `FULL-AUDIT-REPORT.md`, cuando esté disponible.
- `04-titles-and-descriptions.csv`.
- `fixes/03-robots-or-llms.txt`.
- Resultados de auditoría y scripts existentes.
- Identidad visual aprobada (`docs/design-system.md`).
- Condiciones comerciales autorizadas.
- Textos legales aprobados por el propietario.
- Acceso a Cloudflare, DNS, Search Console, Bing Webmaster Tools y GA4 (según autorización).

Si una fuente no está disponible, se registra la dependencia y se solicita aclaración antes de establecer requisitos comerciales o legales definitivos.

## Decisiones resueltas

Las decisiones que antes requerían aprobación se resolvieron en la sesión de aclaración del 2026-12-16 (ver [Clarifications](#clarifications)):

1. **Textos legales** (FR-006): borradores redactados por el equipo, publicados solo tras aprobación del propietario.
2. **Perfiles oficiales** (FR-031): solo los verificados; si no hay ninguno, se omite `sameAs`.
3. **Credenciales de analítica** (FR-089, FR-090): las provee el propietario durante la implementación.
4. **Datos comerciales** (FR-068): se publican los valores vigentes de la constitución.
5. **Contenido comercial y educativo** (FR-048, FR-052, FR-079): el equipo redacta borradores y el propietario los aprueba antes de publicar.

## Validation

La validación de calidad de esta especificación se registra en [`checklists/requirements.md`](./checklists/requirements.md).

## Ampliación 2026-12-17: página pública de precios

**Estado**: pendiente de aprobación editorial · **Origen**: instrucción del propietario del 2026-12-17.

### Historia de usuario

Como potencial empresa contratante, quiero ver los precios y calcular mi inversión mensual o anual
para evaluar Nonify antes de solicitar una demo.

### Requisitos

- **FR-102**: El sitio MUST publicar `/precios` con H1 “Beneficios corporativos al alcance de cualquier empresa.”.
- **FR-103**: La página MUST mostrar Gs. 150.000 + IVA mínimo mensual, 15 colaboradores incluidos, Gs. 10.000 + IVA por adicional, 30 días de prueba, 10% anual, cancelación al final del período y renovación solo expresa.
- **FR-104**: La calculadora MUST permitir elegir colaboradores habilitados y facturación mensual o anual, y mostrar subtotal, IVA, total y ahorro anual.
- **FR-105**: Los precios base MUST renderizarse desde el servidor y provenir de una única fuente de verdad (`services/site/pricing.go`), sin duplicar constantes en JavaScript.
- **FR-106**: El IVA MUST calcularse con importes enteros en guaraníes y documentarse la tasa aplicada como sujeta a revisión fiscal.
- **FR-107**: La página MUST incluir CTA de demo y de propuesta empresarial personalizada.
- **FR-108**: La página MUST permanecer `noindex` y fuera del sitemap hasta su aprobación editorial y publicación.
- **FR-109**: Los datos estructurados MUST representar SoftwareApplication y Offer con el precio real en PYG, sin valoraciones ni resultados prometidos.
- **FR-110**: La navegación y el footer MUST enlazar `/precios`, y la homepage MUST incluir un resumen de precios.

### Criterios de éxito

- **SC-021**: La calculadora coincide con los cálculos del servidor para los casos mínimo, 15, 20 y límite.
- **SC-022**: El CSV, el registro y el HTML son consistentes para las nueve rutas.
- **SC-023**: La página no se indexa ni aparece en el sitemap mientras no esté aprobada.


## Ampliaciones autorizadas (historial)

El propietario autorizó, con posterioridad a la redacción original, las siguientes extensiones. Se
registran como historial para preservar trazabilidad; los requisitos originales FR-001–FR-101 y
NFR-001–NFR-012 no fueron modificados retroactivamente.

| Fecha | Ampliación | Alcance |
|---|---|---|
| 2026-12-16 | Página de precios `/precios` con calculadora y CSV aprobado | FR-102–FR-110, SC-021–SC-023 (ya en este documento) |
| 2026-12-17 | Consentimiento de cookies propio y GA4 deshabilitado por defecto | `resources/js/consent.ts`, política NONIFY-LEG-003; T087 bloqueada |
| 2026-12-17 | Nueve documentos legales embebidos y paquetes de revisión | `resources/content/legal/`, `docs/legal/`; todos `approved=false` |
| 2026-12-17 | Optimización móvil y migración de tipografías a WOFF2 locales | `public/fonts/`, `docs/reviews/mobile-optimization-report.md`; Bunny Fonts discontinuado |
| 2026-12-17 | Integración continua GitHub Actions | `.github/workflows/{ci,security,lighthouse}.yml`, `docs/development/ci.md` |
| 2026-12-17 | Remediación de revisión de código | Compuerta única de publicación, canonical oficial, paridad de precios Go/TS, política de IA en robots/llms; ver `docs/reviews/code-review-remediation.md` |
