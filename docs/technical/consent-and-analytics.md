# Consentimiento de cookies y Google Analytics 4

**Fecha**: 2026-12-17 · **Estado**: implementado en la rama SEO/GEO; GA4 **no activado** en producción.

## 1. Alcance

Solo el sitio público comercial (`nonify.app`). Queda excluido `app.nonify.app`, los paneles
(`/admin`, `/organization`, `/merchant`), las áreas autenticadas, cupones, canjes y formularios
con datos personales.

## 2. Categorías

| Categoría | Estado por defecto | Control |
|---|---|---|
| Estrictamente necesarias | Activas | No desactivables (sesión, CSRF, seguridad) |
| Analítica | **Desactivadas** | Aceptar, rechazar, cambiar o revocar |

No se implementan publicidad personalizada, remarketing, Google Signals ni seguimiento entre
plataformas.

## 3. Configuración

| Variable | Efecto |
|---|---|
| `GA4_MEASUREMENT_ID` | Identificador `G-…`. Sin él o con formato inválido no se carga nada. |
| `GA4_ENABLED` | Habilitación explícita. Cualquier valor distinto de `true` mantiene la integración desactivada. |

Sin ambas variables válidas:

- no se inyecta el script de Google;
- no se envían eventos;
- no se muestra el banner (no hay cookies opcionales que consentir);
- el sitio funciona normalmente.

## 4. Comportamiento

- Antes de aceptar no hay solicitudes a Google ni cookies analíticas.
- Aceptar y rechazar tienen la misma prominencia visual; no hay casillas opcionales premarcadas.
- La decisión se guarda y el banner no se repite mientras sea válida.
- “Preferencias de cookies” en el pie permite cambiar o revocar.
- Rechazar o revocar impide nuevos eventos, elimina el script de GA cuando es posible y borra las
  cookies `_ga`, `_ga_*` y `_gid` accesibles.
- No se condiciona el acceso a la aceptación.

## 5. Registro de preferencias

Clave `nonify_consent` en `localStorage`:

```json
{ "analytics": false, "decidedAt": "2026-12-17T00:00:00.000Z", "policyVersion": "0.2", "schemaVersion": 1 }
```

No se guardan IP, huellas ni identificadores adicionales. **Plazo de validez propuesto**: 12 meses
(365 días), implementado como constante y pendiente de aprobación.

## 6. Consent Mode v2 (básico)

Antes de cargar GA4 se registra `consent default` con `analytics_storage`, `ad_storage`,
`ad_user_data` y `ad_personalization` en `denied`. Con la aceptación se actualiza únicamente
`analytics_storage` a `granted`; las señales publicitarias permanecen en `denied`. No se usa
`wait_for_update` ni se hace carga previa en modo avanzado.

## 7. Eventos

| Evento | Origen |
|---|---|
| `page_view` | Configuración de GA4 |
| `demo_cta_click` | Clic en CTA de demo (`data-analytics-event`) |
| `merchant_cta_click` | Clic en CTA de comercios |
| `demo_request_success` | Servidor confirma la solicitud (flash de sesión) |
| `merchant_request_success` | Servidor confirma la solicitud de comercio |

Los eventos no llevan parámetros con nombres, correos, teléfonos, RUC ni contenido de formularios.
Los eventos de éxito solo se emiten cuando el servidor registró la operación y redirigió con el
estado correspondiente.

## 8. Pruebas

```bash
GOTOOLCHAIN=go1.27.5 go test ./tests/feature -run 'TestConsent|TestAnalytics'
bunx playwright test tests/e2e/consent.spec.ts
```

Evidencia:

- Go: markup solo en el sitio público, ausencia en `/login`, GA4 deshabilitado por defecto,
  identificación inválida rechazada, habilitación explícita requerida.
- Playwright con intercepción de solicitudes (sin datos reales a Google): primera visita sin
  solicitudes, rechazo persistente, aceptación con Consent Mode `denied` → `granted`, revocación
  con borrado de `_ga`, cambio de preferencias.
- Accesibilidad: axe WCAG 2.2 AA sobre `/` y FAQ con el banner presente.
- Capturas: `docs/reviews/consent/consent-banner-mobile.png` y
  `docs/reviews/consent/consent-preferences-mobile.png`.

## 9. Decisiones pendientes

1. Plazo de validez definitivo del consentimiento (propuesto: 12 meses).
2. Aprobación jurídica de la política de cookies.
3. Identificador GA4 real y autorización de activación.
4. Verificación externa de GA4 y Consent Mode en producción.
5. Registro de aceptación de términos por versión (feature independiente).

## 10. Estado de tareas

- **T085**: completada con las pruebas de consentimiento y configuración.
- **T087**: permanece bloqueada hasta contar con identificador real, política aprobada,
  autorización de activación y verificación externa.
