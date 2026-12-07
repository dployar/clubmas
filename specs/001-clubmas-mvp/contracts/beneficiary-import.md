# Contrato de importación de beneficiarios (CSV y Excel)

**Fecha**: 2026-12-06
**Spec**: [spec.md](spec.md) (FR-023, US-11) · **Modelo**: [data-model.md](data-model.md)

## Archivo

- Formatos aceptados: `.csv` (UTF-8, separador coma o punto y coma, con encabezado en la primera
  fila) y `.xlsx` (primera hoja, con encabezado en la primera fila).
- Tamaño máximo: 16 MiB (límite del framework para formularios con archivos).
- Máximo de filas de datos por archivo: 5000.

## Columnas

| Columna | Obligatoria | Reglas |
| --- | --- | --- |
| `email` | Sí | Correo válido; se convierte a minúsculas |
| `nombre` | Sí | Máx. 100 caracteres |
| `documento` | No | Se ignora si se incluye; no se almacena (la spec no exige cédula) |

Los encabezados se comparan sin mayúsculas, minúsculas ni acentos. Si falta una columna
obligatoria o hay columnas desconocidas, el archivo se rechaza completo con la lista de problemas.

## Etapas

1. **Carga** (`POST /empresa/beneficiarios/importar`, campo `file`): se parsea todo el archivo y se
   devuelve la vista previa. No se escribe nada en la base de datos.
2. **Vista previa**: por cada fila, `valid` o la lista de errores.
3. **Confirmación** (`POST .../importar/{preview}/confirmar`): se procesan solo las filas válidas.

## Errores por fila

| Código | Significado |
| --- | --- |
| `missing_email` | Correo vacío |
| `invalid_email` | Formato de correo inválido |
| `missing_name` | Nombre vacío |
| `duplicate_in_file` | El correo se repite dentro del archivo |
| `duplicate_in_organization` | Ya existe una membresía o una invitación pendiente (no aceptada y no vencida) para ese correo en la institución; una invitación vencida se reemplaza por una nueva |

## Resultado de la confirmación

```json
{ "created": 40, "skipped": 3, "invalid": 2, "invitationsSent": 40 }
```

- `created`: membresías nuevas con estado `pending` (el beneficiario queda invitado por correo y
  se activa al registrarse) — filas cuyo correo no tiene cuenta.
- Filas cuyo correo ya pertenece a un usuario verificado: se crea la membresía directamente en
  `active` y se cuenta en `created`.
- Nunca se crean dos cuentas para el mismo correo.

## Aislamiento

- La vista previa se guarda asociada a la institución y al usuario que la subió; solo ese usuario
  (o otro administrador de la misma institución) puede confirmarla.
- La confirmación repite la validación de duplicados contra la institución.

## Baja masiva

Archivo con la columna `email`; cada correo con membresía en la institución pasa a
`deactivated`. Correos inexistentes se informan y no detienen el resto.
