# Nonify — Sistema visual

Guía de tokens, componentes y reglas de uso para el SaaS Nonify.

## Paleta oficial

| Token | Valor | Uso |
|---|---|---|
| `--color-bg` | `#090909` | Fondo principal |
| `--color-surface` | `#18181B` | Tarjetas, tablas, paneles y modales |
| `--color-border` | `#27272A` | Divisores y bordes de contenedores |
| `--color-text` | `#F4F4F5` | Texto principal |
| `--color-muted` | `#A1A1AA` | Texto secundario, ayudas y placeholders |
| `--color-brand` | `#10B981` | Acción principal y acentos |
| `--color-brand-hover` | `#059669` | Hover de acciones principales |
| `--color-brand-light` | `#34D399` | Enlaces, foco y detalles |
| `--color-on-brand` | `#090909` | Texto sobre emerald |
| `--color-border-strong` | `#A1A1AA` | Borde de controles de formulario |

## Estados semánticos

| Estado | Texto | Superficie |
|---|---|---|
| Éxito | `--color-success` (`#34D399`) | `--color-success-surface` (`#052E1F`) |
| Advertencia | `--color-warning` (`#FBBF24`) | `--color-warning-surface` (`#3A2A05`) |
| Error | `--color-danger` (`#F87171`) | `--color-danger-surface` (`#3B0D0D`) |
| Información | `--color-info` (`#60A5FA`) | `--color-info-surface` (`#0B1E3A`) |

Los estados siempre se acompañan de texto o ícono; no dependen solo del color.

## Contraste (WCAG 2.2 AA)

| Combinación | Ratio | Uso |
|---|---|---|
| `#F4F4F5` sobre `#090909` | 18.12:1 | Texto principal |
| `#A1A1AA` sobre `#090909` | 7.77:1 | Texto secundario |
| `#A1A1AA` sobre `#18181B` | 6.91:1 | Texto secundario en tarjetas |
| `#090909` sobre `#10B981` | 7.85:1 | Botones y badges emerald |
| `#090909` sobre `#059669` | 5.28:1 | Hover emerald |
| `#34D399` sobre `#090909` | 10.36:1 | Enlaces y acentos |
| `#F4F4F5` sobre `#10B981` | **2.31:1** | **Prohibido** para texto |
| `#F4F4F5` sobre `#059669` | **3.43:1** | Evitar para texto normal |

Regla: el texto sobre fondos emerald es siempre `--color-on-brand`.

## Componentes

- **Shell**: `cm-shell`, `cm-sidebar`, `cm-main`, `cm-nav`, `cm-nav-item`.
- **Tarjetas**: `cm-card`, `cm-card-body`, `cm-stat`.
- **Tablas**: `cm-table`, `cm-muted`, `cm-empty`.
- **Botones**: `cm-btn` (neutro), `cm-btn-success`/`cm-btn-primary` (emerald), `cm-btn-outline`, `cm-btn-warning`, `cm-btn-danger`, `cm-btn-sm`.
- **Badges**: `cm-badge-success`, `cm-badge-warning`, `cm-badge-info`, `cm-badge-danger`, `cm-badge-neutral`.
- **Formularios**: `cm-input`, `cm-label`, `cm-toolbar`.
- **Marca**: `resources/js/components/BrandWordmark.vue` (wordmark tipográfico “Nonify”).

## Reglas para nuevas pantallas

1. Usar tokens o utilidades derivadas (`bg-bg`, `bg-surface`, `border-border`, `text-text`, `text-muted`, `bg-brand`, `text-on-brand`, `text-brand-light`).
2. No introducir hex de la paleta directamente en las vistas.
3. Mantener `:focus-visible` visible en todo control interactivo.
4. Mobile-first: tablas con scroll horizontal y botones legibles en pantallas chicas.
5. Vouchers, QR y correos usan tratamiento claro propio e independiente del tema oscuro.

## Correción de contraste (2026-12-14)

Todos los pares usados en la interfaz fueron revisados contra los valores de la tabla: texto blanco sobre emerald no se usa; botones primarios usan texto `--color-on-brand`; controles de formulario usan borde `--color-border-strong` (contraste 6.91:1 sobre `#18181B`).
