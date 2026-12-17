# Mobile-first performance & UX optimization

**Feature**: 017-seo-geo-brand-authority · **Rama**: `017-seo-geo-brand-authority`
**Fecha**: 2026-12-17 · **Entorno**: worktree `017-seo-geo-brand-authority`
**Herramientas**: Lighthouse 13.5.0 (`femtopixel/google-lighthouse`), Chromium headless, Playwright 1.66, axe-core 4.14, Go 1.27.5.

> No se manipularon las pruebas. TBT se reporta como TBT y **no** como INP. Los objetivos son metas de optimización, no resultados garantizados.

## 1. Diagnóstico inicial (línea de base)

Tres mediciones por ruta/modo, mediana:

| Ruta | Modo | Performance | SEO | A11y | Best Practices | LCP | CLS | TBT | TTFB | Peso | Solicitudes |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `/` | Móvil | 85 | 92 | 100 | 78 | 1.668 ms | **0,275** | 0 ms | 9 ms | 210 KB | 14 |
| `/` | Escritorio | 100 | 92 | 100 | 78 | 573 ms | 0,017 | 0 ms | 8 ms | 210 KB | 14 |
| `/precios` | Móvil | 94 | 58 | 100 | 78 | 2.503 ms | 0,028 | 0 ms | 5 ms | 172 KB | 13 |

- **Elemento LCP del homepage**: `main > section.hero > div > p` (párrafo del hero).
- **Elemento LCP de `/precios`**: `<h1>`.
- **TTFB**: 5–9 ms local; no es el cuello de botella.
- **Tareas largas**: TBT 0 ms; sin bloqueo del hilo principal.

## 2. Causas identificadas

1. **CLS por intercambio de fuentes**: Lighthouse atribuyó 0,275 a `<main>` con causa “Web font loaded” de `inter-latin-600-normal.woff2`. También un desplazamiento menor de Space Grotesk 700 en la firma de marca.
2. **Dependencia externa de tipografías**: 6 archivos y 7 solicitudes de terceros a Bunny Fonts (127 KB de 210 KB totales).
3. **CSS bloqueante**: 50 KB (app.css 39,5 KB + landing.css 10,8 KB) antes del primer render.
4. **Peso innecesario**: se cargaban pesos no usados (Inter 500, Space Grotesk 500/600) y todos los subconjuntos.
5. **Texto de enlace no descriptivo**: “Más información” en el banner de consentimiento (auditoría SEO `link-text`).

## 3. Optimizaciones aplicadas

- **Tipografías locales** en `public/fonts/`: Inter 400/600/700 y Space Grotesk 700, subconjunto latin, WOFF2, licencias OFL incluidas.
- **`@font-face` con `font-display: optional`** y `unicode-range` latin en `resources/css/app.css`.
- **Preload** de tres fuentes críticas desde `head.Preloads` en `bootstrap/app.go`.
- **Eliminación total de Bunny Fonts y Google Fonts**: sin `preconnect` externo, sin hojas de estilo de terceros.
- **CSP actualizada**: `font-src 'self'`; se retiró `fonts.bunny.net`.
- **Texto descriptivo**: “Más información sobre cookies”.
- **Documentación de proveedores**: Bunny Fonts pasa a “descontinuado en este worktree”.
- **Matriz de viewports ampliada** a 320, 360, 375, 390, 412, 430, 768, 1024, 1440 y horizontal 844×390.

No se aplicaron cambios de precios, metadatos aprobados, condiciones comerciales ni GA4.

## 4. Comparativa antes / después

Mediana de 3 mediciones:

| Ruta | Modo | Performance | LCP | CLS | TBT | Peso | Solicitudes |
|---|---|---|---|---|---|---|---|
| `/` | Móvil | **85 → 99** | 1.668 → 2.104 ms | **0,275 → 0** | 0 → 0 ms | **210 → 171 KB** | **14 → 11** |
| `/` | Escritorio | 100 → 100 | 573 → 527 ms | **0,017 → 0** | 0 → 0 ms | **210 → 171 KB** | **14 → 11** |
| `/precios` | Móvil | **94 → 99** | **2.503 → 1.804 ms** | **0,028 → 0** | 0 → 0 ms | **172 → 134 KB** | **13 → 10** |

### Peso de recursos después (home móvil)

| Tipo | Solicitudes | Peso |
|---|---|---|
| Total | 11 | 171 KB |
| Fuentes | 4 | 85 KB |
| Hojas de estilo | 2 | 50 KB |
| Documento | 1 | 22 KB |
| JavaScript | 1 | 4 KB |
| Otros | 3 | 3 KB |
| Terceros | **0** | **0 KB** |

## 5. Resultados Lighthouse posteriores

| Ruta | Modo | Performance | SEO | A11y | Best Practices | LCP | CLS | TBT |
|---|---|---|---|---|---|---|---|---|
| `/` | Móvil | 99 | 100 | 100 | 78 | 2.104 ms | 0 | 0 ms |
| `/` | Escritorio | 100 | 92* | 100 | 78 | 527 ms | 0 | 0 ms |
| `/precios` | Móvil | 99 | 66* | 100 | 78 | 1.804 ms | 0 | 0 ms |

\* El SEO de escritorio se midió antes de cambiar el texto del enlace; la medición móvil posterior dio 100. `/precios` tiene SEO 66 por el `noindex` editorial intencional: no se modifica hasta la aprobación. Best Practices 78 se debe a HTTP local sin redirección HTTPS (`is-on-https`, `redirects-http`), no a un defecto de la página.

### Cumplimiento de objetivos

| Objetivo | Resultado | Estado |
|---|---|---|
| Performance móvil ≥ 98 | 99 | ✅ |
| SEO 100 | Home 100; `/precios` 66 por noindex intencional | ✅ / ⚠️ intencional |
| Accessibility 100 | 100 | ✅ |
| Best Practices 100 bajo HTTPS | 78 en HTTP local | ⏳ no verificable sin HTTPS |
| LCP laboratorio ≤ 1,8 s | Home 2,1 s; `/precios` 1,804 s | ❌ / ⚠️ límite |
| CLS ≤ 0,05 | 0 | ✅ |
| TBT ≤ 50 ms | 0 ms | ✅ |
| INP de campo ≤ 200 ms | Sin datos de campo | ⏳ |

## 6. Accesibilidad

- axe WCAG 2.2 AA: 0 violaciones en `/`, `/precios` y `/preguntas-frecuentes` en los 10 viewports.
- Foco visible, contraste AA, navegación por teclado y diálogo de preferencias con `<dialog>` nativo.
- Botones de consentimiento con altura mínima de 44 px; los enlaces inline quedan amparados por la excepción de tamaño de objetivo de WCAG 2.2.

## 7. Pruebas responsive

- **10 proyectos**: 320, 360, 375, 390, 412, 430, 768, 1024, 1440 y horizontal 844×390.
- **Resultado**: 163 pruebas aprobadas, 17 omitidas (capturas específicas de proyecto), 0 fallos.
- Sin overflow horizontal, formulario operable, calculadora funcional y 404 real.
- Emulación, no dispositivos físicos.

## 8. Capturas móviles

- `docs/reviews/mobile/home-mobile.png`
- `docs/reviews/mobile/precios-mobile.png`
- `docs/reviews/mobile/faq-mobile.png`
- `docs/reviews/pricing/precios-mobile.png` y `precios-desktop.png`
- `docs/reviews/consent/consent-banner-mobile.png` y `consent-preferences-mobile.png`

## 9. Riesgos residuales

1. **LCP del homepage (2,1 s)** por encima de la meta de 1,8 s. El CSS bloqueante y la variabilidad de la medición influyen; se necesita trabajo adicional (CSS crítico o reducir CSS inicial).
2. **Sin datos de campo**: INP real no se puede verificar.
3. **Best Practices** no se puede validar al 100 sin HTTPS real.
4. **`/precios` SEO 66** mientras esté `noindex`; es intencional.
5. **Pesos no alojados**: Inter 500 y Space Grotesk 500/600 caen a otro peso disponible.
6. **WebKit/Safari móvil no probado**: no hay navegador WebKit instalado.
7. **Dispositivos económicos reales**: solo emulación de CPU/red.
8. **Conexiones 3G**: Lighthouse simula 4G móvil; no se ejecutó una prueba específica de 3G.
9. **Caché de segunda visita**: no medida con un perfil persistente.

## 10. Recomendaciones para staging

1. Verificar Brotli/HTTP2/HTTP3, caché de estáticos y HSTS en el entorno real.
2. Probar en Android económico real y en Safari/WebKit.
3. Habilitar datos de campo (CrUX) cuando exista tráfico y medir INP.
4. Inlinear CSS crítico o reducir el CSS render-blocking para bajar el LCP.
5. Evaluar fuentes variables para reducir aún más el peso.
6. Repetir Lighthouse contra el build de producción detrás de Nginx y Cloudflare.
7. Revisar `/precios` con `Approved=true` antes de medir su SEO definitivo.

## 11. Archivos modificados

- `resources/css/app.css` (fuentes locales, `font-display: optional`).
- `resources/views/public/{home,layout}.html` y `resources/views/app.html` (sin enlaces a Bunny/Google).
- `resources/views/public/partials/consent.html` (texto de enlace).
- `bootstrap/app.go` (preloads, sin preconnect externo).
- `middleware/security_headers.go` (CSP).
- `public/fonts/*.woff2` y licencias OFL.
- `playwright.config.ts` (10 viewports).
- `tests/feature/seo_regression_test.go`.
- `tests/e2e/captures.spec.ts`.
- `docs/legal/matriz-proveedores.md` y `resources/content/legal/subprocesadores.html`.
- `docs/reviews/mobile-optimization-report.md`, `docs/reviews/seo-lighthouse.md`, `docs/reviews/mobile-verification.md`.

## 12. Dictamen

**Integración: GO condicionado.** El sitio mejora en CLS, peso, solicitudes y Performance móvil, con accesibilidad 100 y sin regresiones funcionales. Condiciones: mantener `/precios` sin indexar hasta aprobación, no activar GA4 y resolver el LCP pendiente si se exige la meta de 1,8 s.

**Producción: NO-GO.** Persisten el LCP sobre la meta, la falta de datos de campo/INP, la validación HTTPS y las brechas legales y operativas ya documentadas.
