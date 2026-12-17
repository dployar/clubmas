# Nonify — Sistema de diseño

Documento oficial de identidad visual de **Nonify** (by dployar). Toda pantalla
nueva o modificada debe seguir estas reglas. La implementación de los tokens vive
en `resources/css/app.css` (`@theme` de Tailwind CSS 4).

## Marca

- **Nombre comercial**: Nonify.
- **Representación principal**: `nonify` (minúsculas, Space Grotesk, peso 700).
- **Firma secundaria**: `by dployar`.
- **Eslogan**: Conectá. Compartí. Fidelizá.

### Variantes del logotipo

Archivos SVG en `resources/images/brand/`:

| Variante | Archivo | Uso |
|---|---|---|
| Principal | `nonify-logo.svg` | Interfaz del producto (violeta oscuro con punto rosa) |
| Multicolor | `nonify-logo-multicolor.svg` | Marca y comunicación comercial |
| Monocromática | `nonify-logo-mono.svg` | Una tinta / fondos claros |
| Negativa | `nonify-logo-negative.svg` | Fondos oscuros con contraste suficiente |
| Isotipo | `nonify-isotipo.svg` | Favicon, PWA y app móvil |

La variante multicolor se reserva para aplicaciones de marca y comunicación
comercial; la interfaz usa la variante principal a través de
`resources/js/components/BrandWordmark.vue` (props: `variant`, `size`,
`signature`, `slogan`, `subtitle`).

## Paleta

### Colores de marca

Usar como rellenos, chips, iconos, ilustraciones y acentos. **No** como texto
sobre fondos claros (contraste insuficiente).

| Token | HEX | Función |
|---|---|---|
| `brand-primary` | `#A78BFA` | Violeta, identidad principal |
| `brand-blue` | `#60A5FA` | Empresas y conexiones |
| `brand-amber` | `#FBBF24` | Beneficios y recompensas |
| `brand-pink` | `#F472B6` | Fidelización y comunidad |

### Acción primaria

| Token | HEX | Uso |
|---|---|---|
| `primary` | `#7047C7` | Acciones primarias, enlaces, foco |
| `primary-hover` | `#6238B5` | Hover de acciones primarias |
| `primary-foreground` | `#FFFFFF` | Texto sobre acciones primarias |

### Superficies y textos

| Token | HEX | Uso |
|---|---|---|
| `background` | `#F8F7FF` | Fondo general |
| `surface` | `#FFFFFF` | Tarjetas, tablas, paneles |
| `surface-elevated` | `#F3F0FF` | Encabezados de tabla, chips suaves |
| `foreground` | `#39255C` | Texto principal |
| `muted-foreground` | `#716581` | Texto secundario y ayudas |
| `border` | `#E4DEF2` | Divisores (no controles) |
| `border-interactive` | `#8B7AA8` | Bordes de inputs y controles |
| `focus-ring` | `#7047C7` | Foco visible |

### Superficies temáticas

| Categoría | Fondo | Texto/íconos | Tokens |
|---|---|---|---|
| Identidad digital | `#EDE9FE` | `#7047C7` | `identity-surface` / `identity` |
| Beneficios y recompensas | `#FEF3C7` | `#926000` | `benefits-surface` / `benefits` |
| Empresas y conexiones | `#DBEAFE` | `#245DB0` | `connect-surface` / `connect` |
| Fidelización y comunidad | `#FCE7F3` | `#AD3476` | `community-surface` / `community` |

### Estados semánticos

Separados de los colores de marca. Siempre acompañados de texto o ícono.

| Estado | Texto | Fondo |
|---|---|---|
| Éxito | `#166534` | `#DCFCE7` |
| Advertencia | `#92400E` | `#FEF3C7` |
| Error | `#B91C1C` | `#FEE2E2` |
| Información | `#1D4ED8` | `#DBEAFE` |

El verde se usa exclusivamente como color semántico de éxito.

## Distribución cromática

Referencia orientativa: 60% superficies claras/neutras, 20% violeta, 8% azul,
7% ámbar, 5% rosa. Evitar los cuatro colores de marca en el mismo componente.

## Tipografía

- **Logo y encabezados**: Space Grotesk, peso 600–700.
- **Interfaz, formularios y textos**: Inter, peso 400–500.
- Jerarquía consistente con `h1`–`h4` y clases `cm-title`, `cm-title-sm`.

## Componentes

Clases base en `resources/css/app.css`:

- Estructura: `cm-shell`, `cm-sidebar`, `cm-nav`, `cm-nav-item`, `cm-main`, `cm-brand`.
- Contenedores: `cm-card`, `cm-card-body`, `cm-stat`, `cm-grid`, `cm-page-header`, `cm-title`, `cm-title-sm`, `cm-subtitle`.
- Tablas: `cm-table`, `cm-muted`, `cm-empty`.
- Botones: `cm-btn`, `cm-btn-primary`/`cm-btn-success` (violeta), `cm-btn-outline`, `cm-btn-warning` (ámbar con texto oscuro), `cm-btn-danger`, `cm-btn-sm`.
- Badges: `cm-badge-success`, `cm-badge-warning`, `cm-badge-info`, `cm-badge-danger`, `cm-badge-neutral`.
- Formularios: `cm-input`, `cm-label`, `cm-toolbar`, `cm-alert-warning`.
- Acceso: `cm-auth`, `cm-auth-aside`, `cm-auth-card`, `cm-auth-form`, `cm-link`.

Utilidades derivadas de tokens: `bg-background`, `bg-surface`, `bg-surface-elevated`,
`text-foreground`, `text-muted-foreground`, `bg-primary`, `hover:bg-primary-hover`,
`text-primary-foreground`, `border-border`, `border-border-interactive`,
`text-benefits`, `bg-identity-surface`, `text-connect`, `bg-community-surface`,
`text-success`, `bg-success-surface`, `text-danger`, etc.

## Dirección visual

- Mobile-first, luminosa, minimalista y amigable.
- Tarjetas con bordes redondeados (`--radius-card: 16px`) y sombras suaves (`--shadow-soft`).
- Espaciado generoso; iconografía Lucide/emoji funcional.
- Sin degradados excesivos ni efectos innecesarios.
- Modo claro por defecto; tokens preparados para un futuro modo oscuro (no implementado).

## Accesibilidad (WCAG 2.2 AA)

Ratios verificados:

| Combinación | Ratio |
|---|---|
| `#39255C` sobre `#F8F7FF` | 12.39:1 |
| `#39255C` sobre `#FFFFFF` | 13.18:1 |
| `#716581` sobre `#F8F7FF` | 5.09:1 |
| `#716581` sobre `#FFFFFF` | 5.41:1 |
| `#FFFFFF` sobre `#7047C7` | 6.15:1 |
| `#FFFFFF` sobre `#6238B5` | 7.63:1 |
| `#7047C7` sobre `#F8F7FF` | 5.78:1 |
| `#8B7AA8` sobre `#FFFFFF` | 3.86:1 (controles) |
| `#E4DEF2` sobre `#FFFFFF` | 1.31:1 (solo divisores) |
| `#A78BFA` / `#60A5FA` / `#FBBF24` / `#F472B6` sobre blanco | 2.72 / 2.54 / 1.67 / 2.65 → **no usar como texto** |
| Estados semánticos (texto sobre fondo) | 6.49 / 6.37 / 5.30 / 5.49:1 |
| Superficies temáticas (texto sobre fondo) | 5.18 / 4.84 / 5.27 / 5.06:1 |

Reglas:

- Texto normal ≥ 4.5:1; componentes y foco ≥ 3:1.
- Foco visible con `:focus-visible` (`focus-ring` / `primary`).
- No depender solo del color en estados; incluir texto/ícono y atributos accesibles.
- Respetar `prefers-reduced-motion` (regla global en `app.css`).
- Objetivos táctiles adecuados en móvil.

## Documentos operativos y correos

- **Vouchers/PDF**: fondo blanco, texto negro, cabecera `nonify`; QR oscuro sobre blanco con zona de silencio.
- **Correos**: plantilla clara del framework con marca Nonify (`APP_NAME=Nonify`, `MAIL_FROM_NAME=Nonify`).
- **Impresión**: `@media print` fuerza fondo blanco y texto negro, ocultando navegación y botones.

## Reglas para nuevas pantallas

1. Usar tokens o utilidades; nunca hex de marca directamente en vistas.
2. Usar `cm-*` cuando exista el componente.
3. Verificar contraste y foco antes de mergear.
4. Mantener textos en español, guaraníes (PYG) y zona horaria America/Asuncion.

## Superficie pública y SEO

- Las páginas públicas de contenido usan el layout `resources/views/public/layout.html` y los
  tokens de este documento; las páginas nuevas no duplican CSS inline.
- Una sola estrategia de tipografía local: archivos WOFF2 en `public/fonts/`.
- Inter: pesos 400, 600 y 700 (subset latin). Space Grotesk: peso 700 para logotipo y
  encabezados (subset latin). Los pesos 500/600 no alojados usan el peso disponible más cercano.
- Licencias SIL OFL 1.1 en `public/fonts/OFL-Inter.txt` y `public/fonts/OFL-SpaceGrotesk.txt`.
- `font-display: optional`, `unicode-range` latin y preload de Inter 400, Inter 600 y
  Space Grotesk 700 definido en `head.Preloads` (`bootstrap/app.go`).
- Cache-Control de `/fonts/` en Nginx: `public, max-age=31536000, immutable`.
- Fallbacks: `'Inter', ui-sans-serif, system-ui, sans-serif` y
  `'Space Grotesk', 'Inter', ui-sans-serif, system-ui, sans-serif`.
- CSP: `font-src 'self'`; no se usan proveedores externos de fuentes (Bunny Fonts quedó discontinuado).
- Los tokens canónicos viven en `resources/css/app.css`; `resources/css/landing.css` solo los
  referencia con `var(--color-*)` y no redeclara hex.
- Metadatos, canonical, Open Graph y JSON-LD se generan en servidor con `go.laravel.com/head`.
- Las páginas privadas y de autenticación llevan `noindex, nofollow`.
- La imagen social mide 1200×630 y vive en `public/images/og/`.
- Accesibilidad objetivo: WCAG 2.2 AA (contraste, foco visible, estados no solo por color).

Para cabeceras y caché de despliegue, ver `docs/deployment/seo-and-headers.md`.
