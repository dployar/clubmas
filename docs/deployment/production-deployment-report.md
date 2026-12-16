# Nonify Core · Informe de despliegue a producción

**Fecha:** 2026-12-16 (UTC-3, America/Asuncion)
**Estado global:** BLOQUEADO. No se aprovisionó infraestructura ni se desplegó Nonify Core.

## Resumen

DigitalOcean respondió con un bloqueo de cuenta al intentar registrar la clave SSH de operaciones:

> `403 You need to provide a payment method before trying to create resources under your account`

El MCP de DigitalOcean está conectado y operativo para consultas, pero la cuenta no tiene método de pago asociado.
Toda creación de recursos (clave SSH, VPC, Droplet, firewall) queda rechazada hasta que el titular de la cuenta lo resuelva.
No se solicitaron ni se crearon recursos de pago adicionales.

## Recursos aprovisionados

| Recurso | Estado |
|---|---|
| Proyecto `nonify` | No creado (sin herramientas de proyecto disponibles en el MCP) |
| VPC `nonify-vpc` | No creada |
| Droplet `nonify-01` | No creado |
| Firewall `nonify-firewall` | No creado |
| Clave SSH `nonify-ops` | Rechazada por falta de método de pago |

Consultas realizadas contra la cuenta:

- Droplets existentes: 0.
- Claves SSH existentes: 0.
- VPC existentes: 0.
- Tamaño `s-1vcpu-1gb` disponible: 1 vCPU, 1 GiB RAM, 25 GiB SSD, USD 6,00/mes, regiones `ams3`, `blr1`, `fra1`, `lon1`, `nyc1`, `nyc2`, `sfo2`, `sgp1`, `syd1`, `tor1`.

## Región

No se seleccionó región definitiva porque no hubo aprovisionamiento. La candidata evaluada es `nyc1` (Nueva York):
el plan `s-1vcpu-1gb` está disponible, hay conectividad razonable hacia Paraguay y no existe región de DigitalOcean en Sudamérica.
La decisión queda pendiente de ejecución.

## Release

| Campo | Valor |
|---|---|
| Versión | `v0.1.0-rc.1` |
| Commit | `ff85f4e223092a5ce906d856775915f952976bf7` |
| Tag | `v0.1.0-rc.1` (local y remoto `origin`, resuelve al mismo commit) |
| Rama integrada | `main` (sincronizada con `origin/main`; incluye `chore/mvp-pre-launch-remediation`) |
| MCP Nonify | No integrado (`feat/nonify-mcp` preservado; T072 y SC-010 pendientes) |

La imagen se construyó fuera del VPS desde un checkout limpio del commit etiquetado:

| Campo | Valor |
|---|---|
| Referencia | `nonify-core:v0.1.0-rc.1` |
| Image ID | `sha256:ef2206af96798ff3868b72c0164d7c0e705bf7162bb5fd80dd1c2b04d8deb3fd` |
| Tamaño | 20 158 463 bytes (~20 MB) |
| Usuario | `65534:65534` |
| Arquitectura | `linux/amd64` |

Artefactos y checksums en `~/nonify-release/`:

```
29f33f8fbf2b00dea698a51446403d103ee2893a4bb2c96cedd20f16dd1e8472  v0.1.0-rc.1.image.tar.gz
e67ac27e7026984e76b88efb95bfec56eea21cd824bc04fb89652e9df3631711  v0.1.0-rc.1.deploy.tar.gz
e1afa6a3f0ca090ca12d2f24124510e7fcff7b84e2ce69fe8ce4077c79f004c3  v0.1.0-rc.1.image.txt
```

## Dominios, TLS y correo

- `nonify.app` / `app.nonify.app`: no configurados. La cuenta de Cloudflare accesible por MCP no contiene zonas DNS (`zones_list` devuelve `[]`), y el MCP de Namecheap disponible solo expone registro y disponibilidad de dominios, no gestión DNS.
- TLS: no emitido. No hay origen ni certificado.
- Correo transaccional (Resend): no configurado en producción. Existe una clave de desarrollo en el `.env` local, que no se copió ni se expuso.
- `mcp.nonify.app`: no publicado.

## VPN y seguridad del servidor

No ejecutado: no existe servidor. WireGuard, firewall, SSH por clave, swap, hardening y límites por contenedor quedan pendientes de aprovisionamiento.

## PostgreSQL, backups y recuperación

- PostgreSQL 16 en producción: no desplegado.
- Destino externo de backups cifrados: no configurado. No hay credenciales S3 ni identidad de cifrado disponibles en este entorno. Sin ese destino no se autoriza la incorporación de clientes reales.
- Restauración de verificación: no ejecutada.

## Consumo de recursos

Sin servidor: no hay métricas de RAM, swap, CPU, disco, latencia, reinicios ni eventos OOM.

## Comprobaciones ejecutadas

| Comprobación | Resultado |
|---|---|
| Estado del repositorio y del tag | OK |
| Checkout limpio del commit etiquetado | OK |
| Build de imagen Docker amd64 fuera del VPS | OK |
| Checksums de artefactos de release | OK |
| Aprovisionamiento DigitalOcean | BLOQUEADO (método de pago ausente) |
| Despliegue, migraciones y arranque | No ejecutado |
| Comprobaciones funcionales con cuentas ficticias | No ejecutadas |
| Backup/restauración | No ejecutados |

No se reportan resultados de pruebas no ejecutadas.

## Actualización y rollback

Procedimiento vigente: [runbook v0.1.0-rc.1](mvp-release-candidate.md). Sin despliegue previo no existe rollback que ensayar.
Al habilitarse la infraestructura: transferir los artefactos por WireGuard, cargar la imagen, migrar, arrancar y verificar; ante fallo, conservar la base y volver a la versión anterior o restaurar la última copia verificada.

## Costos

- Costo actual incurrido: USD 0.
- Costo proyectado al desbloquear: USD 6,00/mes (Droplet básico `s-1vcpu-1gb`) más impuestos.
- Backups externos: USD 0 solo si se reutiliza un destino autorizado existente; caso contrario se requiere autorización adicional (Spaces Standard, USD 5/mes) y el piloto queda condicionado.

## Incidencias y riesgos residuales

1. **Bloqueante:** la cuenta de DigitalOcean no tiene método de pago. El titular debe agregarlo en el panel de DigitalOcean para permitir la creación de recursos.
2. **Bloqueante para TLS/DNS:** no hay acceso a la zona DNS de `nonify.app` mediante los MCP disponibles.
3. **Bloqueante para clientes reales:** no hay destino externo de backups cifrados ni llave de descifrado.
4. Sin método de pago no es posible validar el precio final ni la región en ejecución.

## Decisiones

- **Infraestructura operativa: NO-GO.**
- **Nonify Core desplegado: NO-GO.**
- **Piloto comercial: NO-GO.** (Requiere despliegue, comprobaciones y aprobaciones pendientes.)
- **Lanzamiento público general: NO-GO.**
- **MCP público: NO-GO.**
