# Quickstart: validar SEO, GEO, rendimiento y autoridad de marca

**Feature**: `017-seo-geo-brand-authority` · **Date**: 2026-12-16

Guía para ejecutar y comprobar la feature de punta a punta. No contiene la implementación: los
detalles están en [plan.md](./plan.md), [data-model.md](./data-model.md) y
[contracts/](./contracts/).

## Prerrequisitos

- Go 1.27.5 (`go.mod`).
- Bun 1.4 y Node según `package.json`.
- PostgreSQL o Docker Compose para la base de datos.
- Playwright con Chromium para la verificación de viewports.
- Acceso opcional a Schema Markup Validator, Lighthouse y herramientas externas de analítica.

## Preparación

```bash
# 1. Crear el worktree de implementación (desde la raíz del repositorio)
git worktree add .worktrees/017-seo-geo-brand-authority -b 017-seo-geo-brand-authority main

# 2. Copiar los artefactos de Spec Kit (specs/ está ignorado por Git)
mkdir -p .worktrees/017-seo-geo-brand-authority/specs
cp -R specs/017-seo-geo-brand-authority .worktrees/017-seo-geo-brand-authority/specs/

# 3. Trabajar exclusivamente dentro del worktree
cd .worktrees/017-seo-geo-brand-authority
bun install
cp .env.example .env   # ajustar APP_URL, base de datos y credenciales de desarrollo
go run . migrate      # o el comando de migración documentado por el proyecto
bun run dev
```

> No usar credenciales de producción. No ejecutar cambios en Cloudflare, DNS, Search Console, Bing
> o GA4 sin autorización.

## Escenarios de validación

### V1. Páginas legales y compuerta de aprobación (US1)

1. Con el texto legal sin aprobar (`LegalDocument.approved = false`) o `privacy` fuera de
   `published_pages`, `GET /privacidad` → **404** y no aparece en el sitemap ni en el footer.
2. Con `LegalDocument.approved = true` y `privacy` en `published_pages`, `GET /privacidad` → **200**,
   HTML legible, identidad corporativa y contacto verificable. Repetir con `/terminos`.
3. El footer de todas las páginas públicas enlaza a ambas rutas y los enlaces responden 200
   cuando están publicadas.
4. El formulario de demo sigue enviando y muestra el aviso de privacidad junto a él.

### V2. Experiencia móvil (US2)

```bash
bunx playwright install chromium
bunx playwright test tests/e2e/mobile-overflow.spec.ts
```

En 320, 375 y 390 px debe cumplirse `documentElement.scrollWidth <= window.innerWidth`, sin
elementos recortados y con el formulario operable. En tablet/escritorio no debe haber regresiones.

### V3. Metadatos, Open Graph y canonical (US3)

```bash
for path in / /empresas /comercios /colaboradores /preguntas-frecuentes /recursos /privacidad /terminos; do
  echo "== $path"
  curl -s "http://localhost:8000$path" | grep -iE '<title>|name="description"|rel="canonical"|property="og:|name="twitter:'
done
```

Esperado: title y description únicos, canonical absoluto con el host canónico, `og:*` y
`twitter:*` completos. El homepage debe medir 57 caracteres de title y 146 de description según
los metadatos aprobados (si el CSV aún no está disponible, se registra como borrador pendiente).

### V4. JSON-LD (US4)

```bash
curl -s http://localhost:8000/ | grep -o '<script type="application/ld+json">.*</script>'
```

- Parsea sin errores y sin valores nulos.
- Organization, WebSite y SoftwareApplication describen a Nonify y Dployar de forma coherente.
- `sameAs` no aparece si no hay perfiles verificados.
- Validar el HTML en Schema Markup Validator: cero errores.
- En `/preguntas-frecuentes`, el conjunto de FAQPage es idéntico al visible.

### V5. Seguridad de la superficie pública (US5)

```bash
curl -sI http://localhost:8000/ | grep -iE 'strict-transport|referrer-policy|permissions-policy|content-security'
curl -sI http://localhost:8000/login | grep -i robots
```

En HTTPS local o tras el proxy: HSTS con `max-age=31536000`, Referrer-Policy y
Permissions-Policy presentes. Probar login, logout, sesión y envío de formulario sin regresiones.
`/cdn-cgi/*` no debe redirigirse en el entorno desplegado.

### V6. Páginas comerciales, FAQ y confianza (US6, US8)

- `/empresas`, `/comercios`, `/colaboradores` → 200, H1 y metadata propios, ≥600 palabras,
  CTA por audiencia, enlaces desde header/footer y presencia en sitemap.
- Sin testimonios, clientes, logos ni placeholders no autorizados.
- La FAQ coincide con las condiciones comerciales aprobadas y no presenta funciones futuras.

### V7. `sitemap.xml`, `robots.txt`, 404 y `noindex` (US3)

```bash
curl -s http://localhost:8000/sitemap.xml
curl -s http://localhost:8000/robots.txt
curl -s -o /dev/null -w '%{http_code}\n' http://localhost:8000/ruta-inexistente   # 404
curl -s http://localhost:8000/login | grep -i 'noindex'
```

- El sitemap solo contiene URLs públicas indexables.
- `robots.txt` permite el rastreo necesario para leer `noindex` y declara el sitemap.
- Rutas privadas y de auth llevan `noindex, nofollow`.
- Una ruta inexistente responde 404 real, sin redirect ni 200 vacío.

### V8. `llms.txt` y GEO (US9)

```bash
curl -sI http://localhost:8000/llms.txt | grep -i content-type   # text/plain
curl -s http://localhost:8000/llms.txt
```

Cada enlace debe responder 200; sin datos privados; definiciones y FAQ consistentes con las
páginas públicas.

### V9. Recursos (US10)

`/recursos` lista los artículos aprobados; cada artículo tiene URL, metadata y H1 únicos, aparece
en el sitemap, enlaza a una página comercial y ofrece un CTA. Mínimo tres para SC-008.

### V10. Rendimiento y caché (US7)

- Una sola hoja de tipografías y un solo `preconnect`; sin cargas duplicadas.
- `/build/*` responde con `public, max-age=31536000, immutable`; `/images/*` con 30 días.
- Respuestas privadas sin caché pública.
- Medir Lighthouse antes y después con la misma metodología y guardar ambos informes. Reportar
  LCP/INP/CLS de laboratorio y de campo por separado.

### V11. Analítica y monitoreo (US12, externo)

- Si existen credenciales: verificar Search Console, Bing Webmaster Tools y GA4, enviar el
  sitemap y comprobar el evento de solicitud de demo.
- Si no existen: las métricas se registran como `null` y la dependencia queda documentada. No se
  simulan resultados.

### V12. Reevaluación (US13, 2027-01-15)

Repetir las seis consultas de descubrimiento y las dimensiones auditadas con la misma metodología.
Comparar con la línea de base (Health Score 49/100, una URL indexable, enlaces legales 404,
overflow móvil, metadatos incompletos) y marcar las tareas no desplegadas. Posicionamiento,
backlinks y citaciones de IA se reportan como indicadores externos.

### V13. Accesibilidad (NFR-005, constitución VIII)

- Ejecutar axe sobre `/`, `/empresas`, `/comercios`, `/colaboradores`, `/preguntas-frecuentes`,
  `/recursos`, `/privacidad`, `/terminos` y las páginas de comercio/beneficio.
- Revisar manualmente contraste AA, foco visible, navegación por teclado y estados que no dependan
  solo del color.
- Registrar hallazgos y correcciones en `docs/reviews/seo-accessibility.md`.

## Verificación del repositorio

```bash
go test ./...
bun run types:check
bun run check
bun run build
bunx playwright test
```

Resultado esperado: todas las pruebas pasan y el build de frontend termina sin errores. No se
considera completa una tarea cuyos checks fallen.

## Dependencias que pueden bloquear la validación

| Dependencia | Efecto |
|---|---|
| Aprobación de textos legales/comerciales/educativos | Rutas no aprobadas responden 404 |
| `04-titles-and-descriptions.csv` | Metadatos en borrador, no aprobados |
| Perfiles oficiales verificados | `sameAs` omitido |
| Credenciales de Search Console/Bing/GA4 | Métricas en `null` |
| Acceso a Cloudflare/DNS/Nginx de producción | Redirecciones y HSTS no desplegados |
| Acceso a `dployar.com` | US11 queda como acción externa documentada |
