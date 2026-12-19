# Feature Specification: 020 — Commercial Readiness

**Branch**: `feat/020-commercial-readiness` · **Created**: 2026-12-19 · **Status**: Draft

## Context

Nonify v0.1.0-rc.5 está desplegado y la infraestructura está estabilizada.
Esta feature prepara el lanzamiento comercial en Paraguay (Asunción y Gran
Asunción) sin introducir funcionalidades de negocio nuevas ni desplegar.

## Alcance

- Cierre de riesgos operativos residuales (backups, DNS en WSL, validación de
  política Tailscale, licenciamiento, copia de la clave `age`).
- Revisión de los nueve documentos legales existentes contra la implementación
  y las condiciones comerciales; matriz de decisiones para propietario,
  abogado y contador. `approved=false` hasta aprobación expresa.
- Confirmación documental de Cloudinary (DPA, región, retención, eliminación,
  CDN, backups, entrega autenticada, límites Free).
- Mecanismo real de recepción de correo (`hola@`, `beneficios@`) vía Resend
  Inbound, distinguido del envío entregado.
- Validación interactiva de Turnstile en navegador real.
- Verificación de páginas públicas y gates editoriales/legales.
- Consistencia de precios: Gs. 150.000 + IVA/mes (mínimo 15 colaboradores),
  Gs. 10.000 + IVA por colaborador adicional, 30 días de prueba sin conversión
  automática, 10% por pago anual anticipado, comercios gratuitos en el
  lanzamiento, sin comisión por canje, descuentos financiados por el comercio.
- Validación funcional integral aislada (empresa, colaborador, comercio,
  administrador) y aislamiento multiempresa.
- Revisión del flujo de captación `commercial_leads` sin habilitarlo.
- Procedimientos de onboarding comercial.

## Fuera de alcance

MCP de Nonify, GA4, contratación de servicios, cambios de precios, publicación
de documentos legales, envío de correos comerciales, despliegue de rc.6.

## Criterios de aceptación

1. Matriz legal final con decisiones agrupadas por responsable
   (propietario / abogado / contador) y vigencia verificada de la Ley
   7593/2025.
2. Estado documentado y sustentado de Cloudinary, correo y Turnstile.
3. Suite funcional existente en verde contra PostgreSQL 18 desechable,
   incluidos aislamiento por organización y facturación.
4. Precios idénticos en backend, calculadora, landing y contratos.
5. Páginas comerciales con gates intactos; sitemap solo con URLs aprobadas.
6. Onboarding comercial documentado sin crear clientes reales.
7. Dictamen GO/NO-GO comercial con bloqueadores reales.

## Referencias

- `docs/legal/` (paquete de revisión, matrices e inventario de tratamientos)
- `resources/content/legal/` (nueve documentos, `approved=false`)
- `docs/deployment/operations-runbook.md`
- `docs/deployment/tailscale-policy.hujson`
