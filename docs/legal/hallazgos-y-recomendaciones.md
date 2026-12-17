# Hallazgos técnicos y jurídicos, y recomendaciones

**Fecha**: 2026-12-17 · **Alcance**: rama/worktree `017-seo-geo-brand-authority`
**Naturaleza**: borrador técnico para revisión jurídica; no es un dictamen legal.

## 1. Hallazgos técnicos

| # | Hallazgo | Evidencia | Riesgo | Recomendación |
|---|---|---|---|---|
| T1 | No hay proceso automático de eliminación por antigüedad ni anonimización | Código de base de datos y comandos | Incumplimiento de conservación | Feature independiente con job programado y registro |
| T2 | No hay exportación de datos al finalizar el contrato | Solo existe exportación de miembros en Excel | Portabilidad y salida | Implementar exportación segura por titularidad |
| T3 | No hay gestión formal de incidentes | No se encontró procedimiento | Notificación tardía | Runbook, responsable y plazos |
| T4 | Backup externo duradero no autorizado | Informe de despliegue | Pérdida de datos | Destino externo con restauración probada |
| T5 | La clave de Resend disponible es inválida | Informe de despliegue | Correo transaccional inoperativo | Configurar una clave válida sin enviar correo real en pruebas |
| T6 | No hay aceptación de términos por versión | No se encontró registro de aceptación | Falta de trazabilidad contractual | Feature independiente de aceptación versionada |
| T7 | Regiones de proveedores no verificadas | Matriz de proveedores | Transferencias internacionales sin evaluación | Obtener contratos y regiones de cada proveedor |
| T8 | Turnstile no está integrado | Búsqueda en código | Antispam limitado a throttling | Evaluar si se necesita; no declararlo en la lista de subprocesadores |
| T9 | GA4 no habilitado ni verificado externamente; el gestor de consentimiento ya está implementado | `resources/js/consent.ts`, `tests/e2e/consent.spec.ts` | Sin ID real no hay medición; cargar sin consentimiento sería un riesgo | Mantener deshabilitado hasta autorización, ID real y verificación externa |
| T10 | La analítica de campo de CWV no está disponible | Sin tráfico real | No se pueden medir INP de campo | Reportar laboratorio y campo por separado |
| T11 | El correo de contacto no puede verificarse como operativo desde el entorno | Restricción de no enviar correos reales | Contacto legal inoperativo | Verificación manual del propietario antes de publicar |
| T12 | El formulario comercial no registra consentimiento explícito | `handlers/public/leads.go` | Prueba de base jurídica | Añadir checkbox y registro de consentimiento |
| T13 | No hay datos de menores ni verificación de edad | No implementado | Riesgo si se habilita a menores | Restringir términos a mayores de 16 o implementar control |
| T14 | La región de DigitalOcean es Estados Unidos | `nyc1` documentado | Transferencia internacional | Documentar garantías y base legal |

## 2. Hallazgos jurídicos

| # | Hallazgo | Norma | Recomendación |
|---|---|---|---|
| J1 | La Ley 7593/2025 está publicada, pero su vigencia y reglamentación deben confirmarse | Ley 7593/2025 | Dictamen profesional de entrada en vigor y obligaciones |
| J2 | El titular legal es una persona física con RUC; la facturación y el IVA requieren análisis fiscal | Normativa tributaria | Consultar contador/abogado antes de emitir contratos |
| J3 | Nonify y Dployar no deben presentarse como sociedades independientes sin respaldo | Instrucción 2026-12-17 | Redacción consistente en todo el sitio |
| J4 | La información obligatoria del proveedor de comercio electrónico debe estar publicada | Ley 4868/2013 art. 7 | Incluir denominación, domicilio, propietario, correo, teléfono y autoridad de aplicación |
| J5 | Existe derecho de retracto en contratación a distancia para consumidores | Ley 4868/2013 art. 30; Ley 1334/1998 art. 26 | Informar plazos y excepciones; no contradecir derechos irrenunciables |
| J6 | Las cláusulas que limitan responsabilidad pueden ser abusivas frente a consumidores | Ley 1334/1998 art. 28 | Revisar el tope de responsabilidad caso por caso |
| J7 | La publicidad debe ser veraz y verificable | Ley 1334/1998 art. 35 | No publicar testimonios ni métricas no obtenidas |
| J8 | Las transferencias internacionales requieren base y garantías | Ley 7593/2025 | Evaluar mecanismo por proveedor |
| J9 | Los plazos de conservación fiscales deben confirmarse | Normativa tributaria | Validar con asesoría |
| J10 | La aceptación de términos debe poder probarse | Ley 4868/2013; Ley 7593/2025 | Implementar registro versionado |

## 3. Recomendaciones de implementación futura (fuera de esta rama)

1. Feature de gestión de consentimiento y cookies.
2. Feature de aceptación versionada de términos y contratos.
3. Feature de exportación, eliminación y anonimización de datos.
4. Feature de gestión de incidentes y notificaciones.
5. Backup externo y restauración verificada.
6. Integración de verificaciones de buscadores y GA4 con consentimiento.
7. Registro de accesos administrativos a datos de clientes.

Estas recomendaciones no modifican la arquitectura funcional en esta rama SEO/GEO.
