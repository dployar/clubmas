# Quickstart: Validación de 022-commercial-billing-lifecycle

**Estado**: solo especificación, plan y tareas; **implementación no iniciada**. Las reglas propuestas permanecen en estado `pending` hasta aprobación del propietario, abogado y contador.

## Prerrequisitos (futuros)

- Worktree `.worktrees/022-commercial-billing-lifecycle` sobre `main` (`089c9b4`) / rama `022-commercial-billing-lifecycle`.
- Go 1.27.5, Bun, PostgreSQL 18 descartable.
- Base aislada con organizaciones, colaboradores y pagos ficticios; nunca datos de producción.
- No modificar precios aprobados ni activar reglas pendientes durante las pruebas.

## Datos ficticios de prueba

| Caso | Datos |
|---|---|
| Prueba | Organización ficticia con inicio 15/02; vencimiento exacto 17/03 |
| Mensual | 15 plazas base + 5 adicionales con precio Gs. 10.000 netos |
| Anual | Contrato de 15 plazas, 5 altas en mes 3, 10 meses restantes |
| Reemplazo | Colaborador A dado de baja y B asignado a la misma plaza dentro del período |
| Cancelación | Período pagado hasta 30/04; solicitud el 20/04 |
| Pago | Registro con dos pagos parciales y conciliación de diferencia |

## Comandos de validación (cuando se autorice implementar)

```bash
gofmt -l .
go vet ./...
go test -race -p 1 -count=1 ./...
go build ./...
bun run check
bun run types:check
bun run build
```

## Escenarios a comprobar

1. Prueba de 30 días exacta; al vencer sin contratación expresa se suspende acceso y no se crea cargo.
2. Contratación expresa antes o después de la prueba: primer período completo sin prorrateo ni cobro retroactivo, según anclaje aprobado.
3. Alta de colaborador según regla `additional_charge_mode`; si está `pending`, el cierre queda `pending_review`.
4. Baja reflejada en período siguiente; reemplazo en misma plaza según regla aprobada, sin duplicar plaza ni cobro.
5. Reactivación en período ya pagado no duplica cargo.
6. Contrato anual: 15 base + 5 altas mes 3 → neto Gs. 450.000, IVA ilustrativo Gs. 45.000, total Gs. 495.000; precio protegido 12 meses.
7. Baja voluntaria anual sin devolución automática hasta aprobación jurídica.
8. Cancelación en período pagado: acceso hasta fin del período, sin cargo siguiente ni deshabilitación anticipada.
9. Mora/suspensión solo si la regla está aprobada; eventos registrados sin borrar historial.
10. Factura con 20 colaboradores: neto Gs. 200.000, IVA ilustrativo Gs. 20.000, total Gs. 220.000; snapshot y comprobante interno no fiscal.
11. Reenvío concurrente de cierre y pago: idempotente, sin doble cargo/registro.
12. Exportación contable por tenant, checksum verificable y token de un solo uso; sin datos de otra organización.
13. Pruebas de autorización: usuario de organización no puede exportar/conciliar; intentos cruzados 403/404.
