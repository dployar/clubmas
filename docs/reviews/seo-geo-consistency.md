# Consistencia GEO / AEO

## Fuente única

- La FAQ visible y FAQPage se generan desde `services/site/faq.go`.
- `/llms.txt` usa las mismas preguntas y la misma identidad de marca.
- Las condiciones comerciales de la FAQ provienen de la constitución vigente
  (30 días de prueba, mínimo Gs. 150.000 con 15 colaboradores, Gs. 10.000 adicional, 10% anual).

## Verificación automática

- `TestLlmsTxtIsFactualAndPlainText`: 200, `text/plain`, sin rutas privadas.
- `TestFAQStructuredDataMatchesVisibleQuestions`: cada pregunta de FAQPage aparece en la página.
- `TestHomeStructuredDataIsValidAndEntityConsistent`: relación Nonify–Dployar y `sameAs` vacío.

## Riesgos revisados

- No se presentan funcionalidades futuras como disponibles.
- No se exponen datos privados, credenciales ni documentación interna.
- No hay contradicción entre Nonify y Dployar en footer, schema o `llms.txt`.
- Las métricas de citaciones de IA se consideran externas y no garantizadas.
