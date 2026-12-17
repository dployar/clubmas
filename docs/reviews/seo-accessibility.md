# Auditoría de accesibilidad

Herramienta: `@axe-core/playwright` con las etiquetas WCAG 2.0/2.1 A y AA y WCAG 2.2 AA.
Comando: `bunx playwright test tests/e2e/accessibility.spec.ts --project=mobile-390`.

| Página | Violaciones | Resultado |
|---|---|---|
| `/` | 0 | ✅ |
| `/preguntas-frecuentes` | 0 | ✅ |

Revisión manual asociada:

- Foco visible definido con `:focus-visible` en `app.css`.
- Estados semánticos no dependen solo del color (texto + color).
- Contraste de tokens de marca según `docs/design-system.md`.
- Formularios con `<label>` y mensajes de error por campo.

Pendiente: ampliar la ejecución a las páginas publicadas cuando se abran las compuertas y revisar
las pantallas autenticadas.
