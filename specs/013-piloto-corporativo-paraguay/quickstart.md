# Quickstart: Piloto corporativo en Paraguay

Guía de validación del piloto. No contiene la implementación; solo cómo ejecutarla y comprobarla.

## Prerrequisitos

- Go, Node y Docker Compose instalados.
- PostgreSQL del proyecto: `docker compose up -d postgres`.
- `.env` local con `DATABASE_URL`, `APP_KEY` y `APP_ENV=development`.
- Dependencias: `npm install`.

## Preparación

```bash
docker compose up -d postgres
go run . migrate
go run . db:seed          # solo en desarrollo/prueba
npm run build
go run . serve            # http://127.0.0.1:8000
```

Cuentas demo de desarrollo: `admin@clubmas.test`, `empresa@clubmas.test`,
`beneficiario@clubmas.test`, `comercio@clubmas.test`, `operador@clubmas.test`
(contraseña `password`).

## Verificación automatizada

```bash
DATABASE_URL='postgres://clubmas:clubmas_dev@127.0.0.1:5432/clubmas?sslmode=disable' go test ./...
npm run types:check
npm run build
```

Resultado esperado: todas las suites en verde y sin errores de TypeScript.

## Escenario 1 · Usar el club y canjear

1. Iniciar sesión como `beneficiario@clubmas.test`.
2. Recorrer Inicio, Beneficios, Mis cupones, Favoritos y Perfil a 375, 768, 1023 y 1024 px
   (Playwright o devtools). **Esperado**: todas las secciones accesibles, sin desbordes ni
   acciones inalcanzables.
3. Generar un cupón desde un beneficio.
4. Iniciar sesión como `operador@clubmas.test`, abrir `/merchant/coupons`, validar y canjear el
   código. **Esperado**: canje único; un segundo intento informa que ya fue usado.
5. Cerrar sesión y hacer clic en la marca. **Esperado**: ambos llegan a `/`.

## Escenario 2 · Carga inicial en producción

En una base descartable:

```bash
APP_ENV=production DATABASE_URL='...' go run . db:seed
```

**Esperado**: no existen `admin@clubmas.test` ni ninguna cuenta demo, y ninguna cuenta demo quedó
verificada. El seeder de roles sí puede ejecutarse.

## Escenario 3 · Prueba, aceptación y vencimiento

1. Como superadministrador, iniciar la prueba de una empresa y verificar las fechas guardadas.
2. Registrar la aceptación antes del vencimiento.
   **Esperado**: `billing_starts_on` es el primer corte igual o posterior al fin de la prueba;
   no se cobran los días gratuitos ni hay prorrateo.
3. Repetir con otra empresa aceptando después del vencimiento.
   **Esperado**: el período pago empieza en el siguiente corte, sin cobro retroactivo.
4. Con una empresa vencida sin aceptación, intentar abrir beneficios y generar un cupón.
   **Esperado**: catálogo y emisión bloqueados.
5. Generar un cupón antes del vencimiento, dejar vencer la prueba y canjearlo.
   **Esperado**: el canje funciona hasta la expiración del cupón.
6. Dar acceso al mismo empleado por una membresía activa en otra institución habilitada.
   **Esperado**: conserva el acceso.

## Escenario 4 · Cierre de período y pago

1. Crear una empresa con dos programas y tarifas distintas, y membresías activas al corte.
2. Ejecutar el cierre del período.
   **Esperado**: un registro con líneas por programa, cantidades, tarifas, subtotales y total.
3. Reintentar el cierre. **Esperado**: sigue existiendo un solo registro.
4. Cambiar la tarifa y desactivar una membresía después del cierre.
   **Esperado**: el registro no cambia.
5. Registrar un pago parcial y luego el resto con fecha, importe y referencia.
   **Esperado**: el estado pasa de pendiente a parcial y luego a pagado únicamente al alcanzar el total.
6. Provocar un cierre atrasado sin datos suficientes.
   **Esperado**: período y registro quedan pendientes de revisión; el administrador confirma
   manualmente el importe y recién ahí se cierra. No se usa el padrón actual.

## Escenario 5 · Flujo completo del piloto

Habilitación → canje → aceptación → primer cierre pago → registro de transferencia.

**Esperado**: el flujo se completa dentro de la aplicación y el registro figura como interno,
no como factura tributaria. La empresa ve el importe y el estado de pago en
`/organization/subscription`.

## Escenario 6 · Menú por rol

1. Entrar al portal de comercio con un rol de operador y con un rol administrativo.
2. **Esperado**: cada menú muestra solo las acciones de su rol.
3. Intentar una ruta no permitida del otro rol.
   **Esperado**: el servidor responde con error de autorización aunque la ruta se conozca.

## Evidencia para el piloto

- Capturas de los cuatro anchos por sección.
- Salida de `go test ./...`, `npm run types:check` y `npm run build`.
- Registro de los escenarios 3 y 4 con importes antes y después.
- Informe del día 15: empleados que canjearon, ofertas usadas, canjes, uso repetido, ahorro
  verificable e importe estimado.
