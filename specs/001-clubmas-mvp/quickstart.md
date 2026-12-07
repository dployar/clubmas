# Guía rápida de validación: Club Más MVP

**Fecha**: 2026-12-06
**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · **Modelo**: [data-model.md](data-model.md)
**Contratos**: [rutas](contracts/routes.md) · [cupón](contracts/coupon.md) · [importación](contracts/beneficiary-import.md)

Esta guía describe cómo comprobar de extremo a extremo que el producto funciona. No incluye
código de implementación.

## Requisitos previos

- Go 1.27 o superior, Node.js LTS, Git, Docker y Docker Compose.
- La CLI de Laravel (`laravel`), instalada con el instalador oficial.
- Variables de entorno copiadas de `.env.example` a `.env` (sin credenciales reales).

## Puesta en marcha

```bash
cp .env.example .env                 # nunca usar credenciales de producción
docker compose up -d postgres        # base de datos privada, solo red interna
laravel migrate --seed               # esquema + datos de demostración
laravel dev                          # aplicación, worker de colas y frontend
```

Comprobación: `http://127.0.0.1:8000/up` responde 200 (health check integrado).

## Verificaciones

Los comandos exactos dependen del proyecto generado; inspeccionar `package.json` y `go.mod`.
Referencia esperada:

```bash
gofmt -l . && go vet ./... && go build ./...   # formato, análisis estático, compilación
go test ./...                                  # pruebas unitarias, de integración y de concurrencia
npm run check                                  # lint y tipos de TypeScript
npm run build                                  # compilación de producción del frontend
```

En un worktree adicional, usar otro puerto y otra base de datos (variables del `.env` del worktree).

## Escenarios de validación

### V1 — Landing y solicitud comercial (US-06)

1. Abrir `/` desde un teléfono y desde un escritorio.
2. Comprobar encabezado, hero, propuesta de valor, categorías, cómo funciona, secciones de
   empresas y comercios, beneficio destacado y pie de página.
3. Enviar `/solicitar-demo` con datos válidos: la solicitud aparece en `/admin/solicitudes`.
4. Enviarla sin correo: errores por campo y nada registrado.
5. Ver `/sitemap.xml`, `/robots.txt` y la etiqueta canónica de cada página pública.

### V2 — Acceso y verificación (US-08)

1. Invitar un beneficiario: recibe el correo (registrado en el log en desarrollo).
2. Registrarse desde el enlace, iniciar sesión y ver que se pide verificar el correo.
3. Abrir el enlace de verificación y acceder a `/app`.
4. Fallar el acceso 6 veces seguidas: el intento siguiente se limita temporalmente.
5. Recuperar la contraseña y entrar con la nueva.
6. Cerrar sesión: la página privada anterior ya no se muestra.

### V3 — Beneficiarios y aislamiento (US-04, US-11)

1. Usar una organización con suscripción En prueba (una suscripción Pendiente o Vencida bloquea los beneficios). Como administrador de la empresa A, aprobar una solicitud enviada desde el enlace de afiliación.
2. Suspender una membresía: ese beneficiario no puede obtener cupones.
3. Como administrador de la empresa A, abrir una URL de la empresa B: respuesta 404.
4. Importar un CSV con una fila duplicada y un correo inválido: la vista previa marca ambas filas;
   al confirmar, se crean solo las válidas y no hay cuentas duplicadas.

### V4 — Cupón de extremo a extremo (US-01, US-02, US-03)

1. Como beneficiario con membresía activa, buscar "lavadero", filtrar por Automotor y abrir el
   beneficio de SERINSMAQ LAVADERO: precio Gs. 80.000, 10%, final Gs. 72.000, ahorro Gs. 8.000.
2. Pulsar Obtener beneficio: aparece el cupón con QR, código y vencimiento a 48 horas.
3. Decodificar el QR: el contenido es `CLUBMAS-1:<código>` y no contiene datos personales.
4. Como operador del comercio, consultar el código: respuesta válida.
5. Confirmar el canje en una sucursal habilitada: confirmación con el descuento a aplicar.
6. Volver a consultar el código: respuesta `used`.
7. Repetir con un cupón de otro comercio (`wrong_merchant`), con una membresía suspendida
   (`membership_inactive`) y con un cupón vencido (`expired`).

### V5 — Concurrencia de canjes (FR-043)

Ejecutar la prueba automatizada que lanza 20 confirmaciones simultáneas del mismo cupón:
exactamente una responde 200, las demás 422, y `redemptions` tiene una sola fila para el cupón.

### V6 — Comercios y aprobación (US-05, US-10)

1. Como administrador de comercio, crear un beneficio: queda oculto del catálogo.
2. Como superadministrador, aprobarlo: aparece en el catálogo.
3. Editarlo desde el comercio: vuelve a quedar oculto hasta una nueva aprobación.
4. Marcar el comercio inactivo: el beneficio deja de estar disponible.

### V7 — Suscripción y facturación (US-07)

1. Aprobar una solicitud comercial y habilitar la institución: suscripción en prueba con
   vencimiento a 30 días.
2. Registrar la aceptación comercial y configurar la tarifa Gs. 10.000.
3. Con 100 membresías activas y 20 suspendidas, cerrar el período: registro interno de
   Gs. 1.000.000, marcado como interno.
4. Cambiar la tarifa y cerrar otro período: el primero no cambia.
5. Registrar un pago manual: el registro queda pagado y aparece en el historial.
6. Simular el vencimiento de la prueba sin aceptación: la suscripción pasa a vencida y los
   beneficiarios no pueden obtener cupones.

### V8 — Paneles e informes (US-09)

1. El panel de la empresa muestra sus propios conteos y ahorro; coincide con los canjes.
2. Los informes filtran por período y no muestran datos de otra institución.
3. El panel del comercio muestra tasa de canje correcta.
4. La administración general muestra los indicadores de empresas, comercios, cupones e ingresos.

## Criterio de término

El MVP se considera validado cuando los escenarios V1 a V8 pasan, las pruebas automatizadas de
concurrencia, aislamiento y facturación pasan, y el frontend compila sin errores de tipos.
