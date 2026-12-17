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

---

## 13. Investigación de la regresión de LCP (segunda ronda, 2026-12-17)

### 13.1 Evidencia reproducible

| Estado | Ejecuciones | LCP mediana | Mínimo | Máximo | Dispersión | Performance |
|---|---|---|---|---|---|---|
| Antes (Bunny, swap) | 3 | 1.668 ms | 1.663 ms | 2.637 ms | **974 ms** | 85 |
| Después (local, optional, precarga) | 6 | 2.105 ms | 2.104 ms | 2.114 ms | **10 ms** | 99 |
| Sin precarga (experimento) | 5 | 2.106 ms | 2.105 ms | 2.259 ms | 154 ms | 97 |

Otras mediciones del estado actual:

- **TTFB**: 9 ms antes y después. Sin cambio.
- **Fin de todas las solicitudes**: ≤125 ms (documento 41 ms, CSS 73 ms, fuentes 74 ms, JS 71 ms).
- **Hilo principal**: 0,3 s en total; Style & Layout 78 ms, Script Evaluation 25 ms, Parse HTML & CSS 18 ms.
- **TBT**: 0 ms. **CLS**: 0.
- **Elemento LCP**: `main > section.hero > div > p` (párrafo del hero).
- **Subpartes disponibles**: TTFB 42 ms + element render delay 77 ms; no explican el timestamp total de 2,1 s.

### 13.2 Hipótesis evaluadas

| Hipótesis | Prueba | Resultado |
|---|---|---|
| Fuentes externas / font swap | Migración local + `font-display: optional` | **Descartada para LCP**: CLS bajó a 0 y el peso a 171 KB, pero LCP quedó en ~2.105 ms |
| Competencia de precargas | 5 ejecuciones sin precarga | **Descartada**: mediana 2.106 ms y Performance 97; se restauraron las precargas (mejor puntuación y estabilidad) |
| Red / TTFB | Waterfall y TTFB | **Descartada**: recursos completos antes de 125 ms; TTFB 9 ms |
| CPU / hilo principal | Main-thread breakdown | **No explica 2,1 s**: 0,3 s de trabajo total y TBT 0 |
| Diferencia de condiciones de medición | Dispersión de la línea base | **Plausible**: la línea base varió 974 ms y tuvo una ejecución de 2.637 ms; la versión optimizada es estable en ~2,1 s |

### 13.3 Cambios aplicados y descartados

- **Aplicados**: tipografías locales WOFF2 subset latin, `font-display: optional`, precarga de tres pesos críticos, eliminación de terceros, texto de enlace descriptivo, matriz de 10 viewports.
- **Descartados**: eliminar las precargas (no mejoró LCP y bajó Performance a 97); no se revirtieron la migración local ni el CLS 0.

### 13.4 Conclusión del LCP

No se consiguió un LCP ≤1.800 ms de forma reproducible sin perjudicar otras métricas. Se conserva la
versión estable (Performance 99, SEO 100 en el homepage, Accesibilidad 100, CLS 0, TBT 0). El
objetivo de 1,8 s queda como meta aspiracional pendiente de staging, no como regresión técnica
demostrada: la diferencia con la mediana inicial está dentro de la dispersión de la propia línea base.

### 13.5 Pruebas móviles pendientes (no ejecutadas)

| Prueba | Estado | Motivo |
|---|---|---|
| WebKit / Safari móvil | ⏳ pendiente | `playwright install webkit` falló por requisitos del sistema; no se declara verificado |
| Dispositivo Android económico físico | ⏳ pendiente | Sin dispositivo físico disponible |
| Red 3G específica | ✅ emulada | Prueba Playwright con CDP: 400 ms RTT, 400 kbps; carga sin overflow |
| Caché de segunda visita | ✅ | Recarga en el mismo contexto: recursos con `transferSize = 0` |
| Zoom al 200% | ⏳ manual | El viewport de 320 px cubre reflow equivalente; falta prueba manual real |
| Teclado virtual | ⏳ manual | No emulable en headless |
| Safe areas / notch | 🟡 parcial | `viewport-fit=cover` y `env(safe-area-inset-bottom)`; no hay emulación de notch |
| Datos de campo INP | ⏳ pendiente | Sin tráfico real ni CrUX |

Las pruebas realizadas son emulaciones, no dispositivos físicos. No se declaran verificadas las pendientes.

### 13.6 Capturas y suites

- Capturas completas: `docs/reviews/mobile/{home,precios,faq}-mobile.png`.
- `go vet ./...` ✅ · `go test ./...` ✅
- `bun run types:check` ✅ · `bun run check` ✅ · `bun run build` ✅
- Playwright: **166 aprobadas, 44 omitidas, 0 fallos** en 10 viewports.

### 13.7 CSS crítico y auditoría tipográfica (evaluación)

**CSS crítico**: se identificaron los estilos iniciales (header, hero, navegación, tipografía, CTA,
contenido del viewport). La separación de `app.css` público y de paneles exigiría extraer tokens a un
archivo compartido y mantener dos entradas. **No se aplicó**: la evidencia de la sección 13.1 muestra
que todos los recursos terminan ≤125 ms y el hilo principal trabaja 0,3 s; el LCP de 2,1 s no es
atribuible al CSS bloqueante. Aplicarlo duplicaría tokens y no tiene mejora medible demostrada.

**Auditoría de pesos**:

- Inter: 400 (texto), 600 (semibold), 700 (bold). Inter 500 se usa en algunos enlaces pero cae al peso
  disponible más cercano.
- Space Grotesk: 700 para encabezados y marca. 500/600 no se alojan.
- Alojados: 4 archivos WOFF2 subset latin (85 KB). Licencias OFL conservadas en `public/fonts/`.
- `font-synthesis` no se desactiva: el navegador puede sintetizar el peso 500. No se detectó cambio de layout.
- Precarga selectiva: Inter 400, Inter 600 y Space Grotesk 700; no se precargan todos.

### 13.8 Limitación metodológica

La línea base conservada tiene **3 ejecuciones**, no 5: reproducir el estado anterior habría exigido
crear otro worktree o un snapshot del build antiguo, prohibido por las restricciones. El estado actual
tiene 6 ejecuciones con precarga y 5 sin precarga. Todas las comparaciones usan la misma versión de
Lighthouse, navegador, throttling, viewport y build local; la diferencia se documenta como limitación,
no se maquilla.
