# Inventario de tratamientos de datos personales

**Estado**: borrador técnico para revisión jurídica · **Fecha**: 2026-12-17
**Fuente**: código del repositorio, modelos de `models/`, rutas y documentación de despliegue.

> No describe como implementados controles que no existen en el código. Las medidas marcadas
> “pendiente” son hallazgos, no afirmaciones de cumplimiento.

## 1. Actividades de tratamiento

| Actividad | Datos | Titulares | Finalidad | Base propuesta | Rol | Conservación |
|---|---|---|---|---|---|---|
| Registro y autenticación | Nombre, correo, teléfono, contraseña (hash), sesiones | Colaboradores, administradores, operadores | Acceso seguro | Contrato / interés legítimo | Nonify responsable | Cuenta + 12 meses (propuesta) |
| Membresías e invitaciones | Organización, rol, estado, correo | Colaboradores y personal de empresa/comercio | Autorización y acceso | Contrato | Encargado | Cuenta + 12 meses |
| Catálogo y favoritos | Beneficio consultado, favorito | Colaboradores | Prestar el servicio | Contrato | Encargado | Cuenta + 12 meses |
| Cupones y canjes | Cupón, comercio, fecha, estado, canje | Colaboradores | Emitir y validar beneficios | Contrato | Encargado | Activa + 12 meses |
| Puntos y reconocimientos | Puntos, evento, saldo | Colaboradores | Programa de la organización | Contrato | Encargado | Según programa |
| Solicitud comercial | Nombre, empresa, RUC, correo, teléfono, mensaje | Responsables de empresa/comercio | Contacto comercial | Medidas precontractuales | Nonify responsable | 24 meses (propuesta) |
| Perfil de comercio y sucursales | Responsable, correo, teléfono, dirección | Comercios | Publicar beneficios | Contrato | Nonify responsable/encargado | Contrato + 12 meses |
| Facturación y suscripción | Plan, período, comprobantes, pagos | Empresa contratante | Cobro y obligación legal | Contrato / obligación legal | Nonify responsable | Plazo tributario (pendiente) |
| Avatares | Imagen, identificador público | Usuarios y comercios | Personalización | Contrato | Encargado (Cloudinary) | Mientras exista la cuenta |
| Correo transaccional | Correo, nombre, contenido | Usuarios e invitados | Invitación, verificación, recuperación | Contrato | Encargado (Resend) | Según proveedor |
| Logs y auditoría | IP, user agent, acción, actor, fecha | Usuarios y operadores | Seguridad | Interés legítimo / legal | Nonify responsable | 90 días / 12 meses (propuestas) |
| Cookies y analítica | Sesión, CSRF, consentimiento; analítica solo opt-in | Visitantes | Seguridad y medición | Necesaria / consentimiento | Nonify responsable | Sesión / según proveedor |
| Backups | Copia de la base | Todos | Recuperación | Interés legítimo | Nonify responsable | 35 días (propuesta) |
| Exportación de miembros | Datos de colaboradores en Excel | Organización | Portabilidad operativa | Contrato | Encargado | Generada a solicitud |
| Soporte y acceso de administradores | Datos de cuenta consultados | Usuarios | Soporte y seguridad | Interés legítimo | Nonify responsable | Según logs |

## 2. Aislamiento multiempresa

- Los datos operativos se asocian a `organization_id` o a entidades dependientes.
- El middleware de membresía valida la pertenencia y el rol en servidor.
- Los operadores de comercio acceden a la validación del cupón, no al perfil completo de la persona.
- Los administradores de plataforma tienen acceso privilegiado; su actividad debe auditarse
  (`audit_logs`) y revisarse periódicamente.

## 3. Datos sensibles

No se requieren datos de salud, biometría, religión, política ni financieros sensibles para el
servicio. Si una organización los cargara en campos libres, incumpliría la política de uso aceptable.

## 4. Menores

El servicio es B2B y para personas adultas. No hay verificación de edad implementada; se recomienda
no habilitar cuentas de menores de 16 años sin el consentimiento legal exigido.

## 5. Brechas detectadas

- No existe proceso automático de eliminación ni exportación al finalizar el contrato.
- No hay gestión formal de incidentes documentada.
- No hay backup externo duradero autorizado.
- La aceptación de términos por versión no está implementada.
- La región efectiva de varios proveedores no está verificada.

## Actualización avatares (2026-12-17, borrador)

- Almacenamiento de avatares en Cloudinary con separación por entorno `nonify/development|staging|production` y credenciales propias; `public_id` opaco sin datos personales.
- Se eliminan metadatos EXIF/geolocalización de JPEG/PNG antes de subir; WebP se entrega con `fl_strip_profile`.
- Auditoría de cambios de avatar sin nombres ni secretos; imágenes de organizaciones no se publican en páginas públicas.
- No se aprueban ni publican documentos legales en esta iteración.
