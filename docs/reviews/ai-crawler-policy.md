# Política de rastreadores de IA

**Fecha**: 2026-12-17 · **Estado**: implementada en robots.txt/llms.txt, pendiente de aprobación del propietario.

## Conceptos diferenciados

- **Búsqueda**: rastreo e indexación para resultados de buscadores clásicos y búsqueda con IA.
- **Recuperación para consultas de usuario**: un agente visita una URL porque una persona le pidió
  información; no implica entrenamiento.
- **Entrenamiento**: recolección de contenido para construir o ajustar modelos; algunos tokens no son
  un crawler propio sino una señal que el proveedor consulta sobre el rastreo de su bot.

## Política propuesta

1. Permitir buscadores y rastreadores de descubrimiento.
2. Permitir agentes asociados a consultas iniciadas por usuarios.
3. Bloquear los tokens/rastreadores identificados oficialmente como destinados al entrenamiento.
4. No exponer rutas privadas, credenciales ni documentación interna.

## Fuentes oficiales consultadas (2026-12-17)

- OpenAI — Overview of OpenAI Crawlers: `https://developers.openai.com/api/docs/bots`
  (GPTBot: entrenamiento; OAI-SearchBot: búsqueda; ChatGPT-User: acciones por solicitud del usuario).
- Anthropic — Does Anthropic crawl data from the web: `https://support.anthropic.com/en/articles/8896518`
  (ClaudeBot: entrenamiento; Claude-SearchBot: búsqueda; Claude-User: consultas de usuario).
- Google — Common crawlers and user agents: `https://developers.google.com/crawling/docs/crawlers-fetchers/google-common-crawlers`
  y token `Google-Extended` para uso en entrenamiento/grounding de Gemini.
- Apple — About Applebot: `https://support.apple.com/en-us/119829`
  (`Applebot-Extended` controla el uso de contenido rastreado por Applebot para sus modelos).
- Common Crawl — `CCBot` y su uso en datasets públicos empleados para entrenamiento.

## Implementación

| Token / agente | Función | Política |
|---|---|---|
| `*` (buscadores estándar) | Descubrimiento e indexación | `Allow: /` |
| `OAI-SearchBot` | Búsqueda de OpenAI | `Allow: /` |
| `ChatGPT-User` | Consulta iniciada por usuario | `Allow: /` |
| `PerplexityBot` | Búsqueda/recuperación | `Allow: /` |
| `Claude-SearchBot` | Búsqueda de Anthropic | `Allow: /` |
| `Claude-User` | Consulta iniciada por usuario | `Allow: /` |
| `GPTBot` | Entrenamiento OpenAI | `Disallow: /` |
| `ClaudeBot` | Entrenamiento Anthropic | `Disallow: /` |
| `Google-Extended` | Uso para entrenamiento Gemini | `Disallow: /` |
| `Applebot-Extended` | Uso para modelos Apple | `Disallow: /` |
| `CCBot` | Dataset Common Crawl | `Disallow: /` |

Implementado en `handlers/public/seo.go` y documentado en `handlers/public/llms.go`. Las pruebas
`TestRobotsDeclaresAIPolicy` y `TestLlmsDeclaresAIPolicy` verifican ambas superficies.

## Límites

Esta política es una **declaración de preferencia** basada en los mecanismos publicados por cada
proveedor. No es un control de acceso, no bloquea tráfico por sí sola y **no garantiza la exclusión
del entrenamiento**: un incumplimiento solo puede abordarse por mecanismos contractuales o técnicos
fuera de `robots.txt`. No se afirma lo contrario en robots.txt ni en llms.txt.
