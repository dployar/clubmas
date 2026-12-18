# Nonify Core · Migración de producción a Neon PostgreSQL 18

**Fecha:** 2026-12-16 (America/Asuncion)
**Estado:** cutover ejecutado y verificado.
**Autorización:** validación de compatibilidad, migraciones y cambio controlado de producción.

## Infraestructura

| Componente | Valor |
|---|---|
| Aplicación | DigitalOcean `nonify-01`, `nyc1`, 1 vCPU / 1 GiB RAM, USD 6/mes |
| Host público | `https://app.nonify.app` |
| PostgreSQL | Neon `Nonify-Prod` (`silent-darkness-01943743`) |
| Organización | Dployar (`org-super-smoke-98516335`) |
| Región Neon | `aws-us-east-2` (Ohio) |
| Branch/base | `production` (`br-late-night-bdwgfzwt`) / `nonify_prod` |
| Versión | PostgreSQL 18.7 |
| Plan | Free, USD 0 |
| Runtime | Rol `nonify_app` por conexión pooled |
| Migraciones y backups | Rol `neondb_owner` por conexión directa |

No se creó otro proyecto Neon ni se contrataron servicios adicionales.

## Inventario de la base anterior

| Dato | Cantidad |
|---|---:|
| Usuarios | 1 |
| Organizaciones | 0 |
| Comercios | 1 |
| Sucursales | 1 |
| Beneficios | 0 |
| Cupones | 0 |
| Canjes | 0 |
| Sesiones | 96 |
| Migraciones aplicadas | 39 |
| Tamaño de base | 9639 kB |

El único comercio era `Comercio Ficticio QA`, la sucursal `Sucursal Centro` y el usuario pertenecía al dominio `nonify.app`. No había datos comerciales reales, cupones, canjes ni organizaciones. Se clasificó como datos ficticios de QA y registro inicial del administrador.

**Decisión:** inicializar Neon con las migraciones oficiales, el seeder `roles` y el administrador inicial. No se copiaron los datos ficticios de QA. El respaldo y el volumen local se conservan íntegramente.

## Compatibilidad PostgreSQL 18

| Comprobación | Resultado |
|---|---|
| 39 migraciones sobre PG18.7 | PASS |
| Seeder `roles` | PASS |
| Admin bootstrap | PASS |
| Escritura por pooler PgBouncer en modo transacción | PASS |
| pgx con sentencias preparadas de protocolo | PASS |
| Pruebas unitarias | PASS |
| Pruebas de integración | PASS |
| Pruebas feature (118) | PASS en PostgreSQL 18 local |
| Prueba de carga de 20 canjes | PASS en PostgreSQL 18 local (1,16 s) |
| Restauración de respaldo PG16 en PG18 | PASS |
| Restauración de respaldo de Neon en PG18 | PASS |

La prueba de carga contra Neon tardó 1m45s y excedió el umbral de un minuto; contra PostgreSQL 18 local pasó en 1,16 s. La diferencia es latencia de red, no comportamiento del motor.

Las migraciones no usan `LISTEN/NOTIFY`, tablas temporales, `SET` de sesión ni bloqueos de sesión. El bloqueo de migraciones requiere sesión estable, por eso usan la conexión directa. El pooler de Neon usa PgBouncer en modo transacción con `max_prepared_statements=1000`, compatible con pgx.

## Preparación de Neon

- Pooler habilitado en modo transacción.
- Rol `nonify_app` con lectura/escritura sobre `nonify_prod.public`, sin `CREATE` de esquema y con uso de secuencias.
- 39 migraciones aplicadas en `nonify_prod`.
- Seeder `roles`: 5 roles, 7 permisos, 13 relaciones rol-permiso.
- Administrador inicial `admin@nonify.app` creado. El correo se marcó verificado mediante intervención documentada porque el envío real con Resend no está operativo.

## Cutover

**Imagen utilizada:** `nonify-core:v0.1.0-rc.1` (`sha256:ef2206af96798ff3868b72c0164d7c0e705bf7162bb5fd80dd1c2b04d8deb3fd`).

1. Se detuvieron `app`, `worker` y `scheduler`; se conservaron `nginx` y el PostgreSQL local.
2. Se generó y verificó el respaldo definitivo cifrado.
3. Se confirmó que no había escrituras activas en la base anterior.
4. Se activaron `app.env` pooled y `compose.env` sin `NONIFY_DB_ENV_FILE`.
5. Se levantaron `app`, `worker`, `scheduler` y `nginx` con el Compose sin PostgreSQL local.
6. Se detuvo el contenedor PostgreSQL local sin eliminar su volumen.

Copias de rollback en el VPS: `app.env.pre-neon` y `compose.env.pre-neon`.

## Verificación de producción

| Comprobación | Resultado |
|---|---|
| `https://app.nonify.app/up` | 200 |
| Login | PASS, redirección a `/admin` |
| Panel administrativo | PASS |
| `/admin/merchants` y `/admin/benefits` | PASS |
| Sesión conservada tras reiniciar app | PASS |
| Reconexión tras suspender el compute de Neon | PASS |
| Worker y scheduler | Activos, sin errores |
| Persistencia en Neon | PASS |
| TLS entre app y Neon | `sslmode=require`, `channel_binding=require` |

Los flujos de emisión/canje, doble canje y aislamiento entre organizaciones se validaron en las suites automatizadas sobre PostgreSQL 18. No se cargaron datos de prueba en producción para reproducirlos.

Los 403 intermitentes vistos durante las comprobaciones provinieron de Cloudflare (error 1010, firma del cliente Python), no de Nonify.

## Latencia y recursos

| Métrica | Antes | Después |
|---|---:|---:|
| RAM disponible | 427 MB | 474 MB |
| Uso de contenedores | ~77 MiB | ~32 MiB |
| Contenedores | app, worker, scheduler, nginx, PostgreSQL | app, worker, scheduler, nginx |

- Latencia consulta VPS→Neon: **18,7–19,0 ms**.
- Latencia HTTPS `/login` desde el VPS: **112–160 ms**.
- PostgreSQL local: detenido, volumen persistente intacto.

## Backups, RPO y RTO

- Neon Free: historial de **6 horas** (hasta 1 GB de cambios), **1 snapshot manual**, sin snapshots programados.
- Respaldo externo cifrado de Neon generado y restaurado en una base aislada: `users=1`, `roles=5`, `migrations=39`.
- Respaldo definitivo del PostgreSQL local también verificado.
- Llave de descifrado custodiada fuera del VPS.
- RPO sin destino externo: hasta 6 horas. RTO: depende de un respaldo externo disponible.
- El destino externo duradero sigue pendiente de autorización.

## Rollback

- Antes de nuevas escrituras en Neon: restaurar `app.env.pre-neon` y `compose.env.pre-neon`, y reiniciar el PostgreSQL local.
- Después de escrituras en Neon: detener procesos, conciliar ambos estados y no descartar datos.
- Se conservan la base local, su volumen y los respaldos cifrados.

## Limitaciones del plan Free

- Sin snapshots programados ni retención prolongada.
- Sin SLA de disponibilidad.
- 1 GB de almacenamiento por proyecto y 100 horas de cómputo por proyecto.
- El historial corto no cubre errores detectados tarde ni la pérdida de la cuenta.

Mantener bloqueada la incorporación de clientes reales hasta disponer de un destino externo de recuperación autorizado y una restauración completa verificada.
