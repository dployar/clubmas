# Verificación móvil y responsive

Herramienta: Playwright + Chromium. Comando: `bunx playwright test`.

| Proyecto | Viewport | Resultado |
|---|---|---|
| mobile-320 | 320×640 | ✅ 4/4 |
| mobile-375 | 375×812 | ✅ 4/4 |
| mobile-390 | 390×844 | ✅ 4/4 |
| tablet-768 | 768×1024 | ✅ 4/4 |
| desktop-1024 | 1024×768 | ✅ 4/4 |
| desktop-1440 | 1440×900 | ✅ 4/4 |

Total: **24 pruebas aprobadas**.

Cobertura:

- `document.documentElement.scrollWidth <= window.innerWidth` en `/` y `/preguntas-frecuentes`.
- Formulario de demo visible y operable.
- Página 404 con estado real y sin overflow.

Correcciones aplicadas:

- `min-width: 0` en hijos de grids y en la tarjeta del teléfono.
- Chips del teléfono con `flex-wrap`.
- Paddings adaptativos por debajo de 380 px.
- `overflow-wrap` en tarjetas, pills y aliados.
- `break-words` en páginas de contenido y fichas de comercio/beneficio.

Pendiente: las páginas con compuerta cerrada (legales, comerciales y recursos) comparten el layout
verificado; se revalidan cuando el propietario apruebe su publicación.

## Ampliación 2026-12-17

Matriz de 10 proyectos: 320, 360, 375, 390, 412, 430, 768, 1024, 1440 y horizontal 844×390.
Resultado de la suite Playwright completa: **163 aprobadas, 17 omitidas, 0 fallos**. Sin overflow
horizontal, formularios operables, calculadora funcional y 404 real. Son emulaciones, no
dispositivos físicos. Detalle en `docs/reviews/mobile-optimization-report.md`.
