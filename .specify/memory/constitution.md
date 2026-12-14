<!--
Sync Impact Report (temporal; eliminar antes de confirmar la constitución)

- Version change: (scaffold sin completar, sin versión) → 2.0.0
- Modified principles: ninguno (el archivo anterior era la plantilla sin rellenar)
- Added sections:
  - Identidad y propósito
  - Principios I–XIII (Simplicidad y experiencia de usuario; Arquitectura tecnológica;
    Compatibilidad con Laravel Go; Seguridad y privacidad; Integridad de beneficios y cupones;
    Modelo comercial; Independencia comercial; Diseño y accesibilidad; Calidad y pruebas;
    Git Worktrees y control de versiones; Spec-Driven Development; Infraestructura y operación;
    Desarrollo incremental)
  - Gobernanza
- Removed sections: ninguno
-->

# Club Más Constitution

## Core Principles

### I. Simplicidad y experiencia de usuario

- Priorizar una experiencia mobile-first.
- Diseñar interfaces intuitivas, rápidas y accesibles.
- Reducir al mínimo los pasos necesarios para obtener un beneficio.
- El flujo principal debe ser: acceder, explorar, seleccionar, generar cupón y utilizar.
- Evitar funcionalidades innecesarias y procesos administrativos complejos.
- No exigir la instalación de aplicaciones nativas.
- Utilizar una PWA cuando aporte valor real.

### II. Arquitectura tecnológica

El stack tecnológico oficial del proyecto será:

- Laravel Go como framework full-stack.
- Golang como lenguaje backend.
- Vue 3 con TypeScript para el frontend.
- Inertia.js para la integración frontend/backend.
- Tailwind CSS para estilos.
- shadcn-vue para componentes de interfaz.
- PostgreSQL como base de datos.
- Docker Compose para entornos y despliegues.
- Nginx como proxy inverso y gestión HTTPS.
- Cloudflare para DNS, CDN y protección perimetral.
- Resend para correos transaccionales.
- GitHub para control de versiones.

Principios arquitectónicos:

- Utilizar un monolito modular.
- Mantener frontend y backend en un único repositorio.
- Priorizar las funcionalidades nativas de Laravel Go.
- No implementar una API REST independiente salvo necesidad justificada.
- No utilizar Laravel PHP, Goravel, Nuxt, Nitro, Supabase ni Vercel como componentes obligatorios.
- No introducir microservicios durante el MVP.
- No incorporar Redis salvo necesidad demostrada.
- Mantener las reglas de negocio independientes de la interfaz.
- Utilizar transacciones de base de datos para operaciones críticas.
- Evitar sobreingeniería y dependencias innecesarias.
- Documentar las decisiones arquitectónicas relevantes.

### III. Compatibilidad con Laravel Go

Laravel Go es un framework relativamente reciente.

Todos los desarrolladores y agentes deberán:

- Consultar la documentación oficial en https://laravel.com/go.
- Consultar la documentación correspondiente a la versión instalada.
- Leer las instrucciones y skills oficiales incluidas en el proyecto.
- Verificar las APIs reales del framework antes de utilizarlas.
- No asumir que Laravel Go funciona exactamente igual que Laravel PHP.
- No confundir Laravel Go con Goravel.
- No inventar métodos, paquetes, comandos ni funcionalidades.
- Validar la compatibilidad de las dependencias.
- Realizar pruebas técnicas de las funcionalidades críticas antes de comprometer la arquitectura.
- Documentar cualquier limitación del framework.

### IV. Seguridad y privacidad

- Aplicar seguridad desde el diseño.
- Implementar autenticación segura.
- Implementar autorización basada en roles y permisos.
- Garantizar el aislamiento multi-tenant.
- Verificar la pertenencia institucional en todas las operaciones protegidas.
- No confiar en identificadores de empresa proporcionados por el cliente sin validación.
- Aplicar el principio de mínimo privilegio.
- Validar los datos en el servidor.
- Implementar protección CSRF, XSS, SQL Injection y ataques de fuerza bruta.
- Implementar rate limiting en operaciones sensibles.
- Utilizar cookies y sesiones seguras.
- Proteger los secretos mediante variables de entorno.
- No almacenar credenciales en el repositorio.
- Minimizar la recopilación de datos personales.
- No exigir números de cédula cuando existan alternativas suficientes.
- No almacenar información médica, financiera o laboral innecesaria.
- Mantener registros de auditoría de operaciones sensibles.
- Cumplir la normativa paraguaya aplicable.
- Evitar exponer datos personales en logs, códigos QR o mensajes de error.

### V. Integridad de beneficios y cupones

- Cada cupón debe tener un identificador único y seguro.
- Los códigos QR no deben contener información personal.
- Los códigos deben ser difíciles de predecir.
- Los cupones deben validarse en el servidor.
- Cada cupón debe tener una vigencia definida.
- Los cupones de un solo uso no podrán reutilizarse.
- Los canjes deben ser atómicos e idempotentes.
- Las operaciones concurrentes no podrán producir canjes duplicados.
- Solo los operadores autorizados podrán confirmar un canje.
- Los beneficiarios deshabilitados no podrán generar ni canjear cupones.
- Las condiciones comerciales deberán ser transparentes.
- Los canjes confirmados deberán conservar trazabilidad.

### VI. Modelo comercial

- Priorizar ingresos recurrentes B2B.
- Ofrecer 30 días de prueba gratuita a las empresas.
- Aplicar un modelo comercial híbrido: mínimo mensual de Gs. 150.000 por organización, que incluye hasta 15 colaboradores, más Gs. 10.000 mensuales por cada colaborador adicional.
- Otorgar 10% de descuento por pago anual anticipado.
- Proteger las condiciones comerciales contratadas por 12 meses desde la contratación.
- Permitir configurar tarifas por empresa y programa.
- Permitir descuentos por volumen y acuerdos comerciales particulares por organización.
- Mantener gratuita la afiliación de comercios aliados durante el lanzamiento, sin comisiones por canje.
- Versionar las tarifas con fecha de vigencia y preservar inmutables las facturas y períodos cerrados.
- Tratar los valores comerciales como configuración inicial, no como constantes inmutables del código.
- Cobrar por colaboradores activos y habilitados, no por uso efectivo de beneficios.
- Utilizar importes enteros en guaraníes (PYG), sin punto flotante.
- No cobrar directamente a los empleados por acceder a los beneficios.
- No cobrar inicialmente afiliación, mensualidad ni comisiones a los comercios.
- Cada comercio establece y financia sus propios descuentos.
- Los pagos por productos y servicios se realizan directamente al comercio.
- Permitir programas diferenciados de fidelización de clientes y socios.
- No activar suscripciones de pago sin aceptación comercial.
- Mantener trazabilidad de los períodos de facturación.

### VII. Independencia comercial

- Club Más debe operar independientemente de SERINSMAQ LAVADERO.
- Todos los comercios aliados deben recibir un tratamiento neutral.
- No favorecer artificialmente comercios pertenecientes a los propietarios.
- Mantener separados los ingresos de Club Más y los ingresos de los comercios.
- No subsidiar descuentos sin autorización expresa.
- No presentar prospectos como clientes confirmados.
- No publicar marcas, logotipos o testimonios sin autorización.

### VIII. Diseño y accesibilidad

- Utilizar español como idioma inicial.
- Utilizar guaraníes como moneda principal.
- Utilizar la zona horaria America/Asuncion.
- Mantener una identidad visual moderna, profesional, luminosa y cercana.
- Utilizar la identidad multicolor de Nonify: violeta como color dominante de marca, con azul, ámbar y rosa en funciones diferenciadas sobre superficies claras y lavanda.
- No utilizar negro ni verde esmeralda como colores de identidad de marca; el verde se reserva al estado semántico de éxito.
- Utilizar Space Grotesk para logotipo y encabezados, e Inter para interfaz y textos.
- Utilizar el logotipo Nonify en sus variantes aprobadas (principal, multicolor, monocromática, negativa e isotipo) y la firma “by dployar”.
- Mantener el modo claro como tema predeterminado y una arquitectura de tokens que permita un modo oscuro futuro.
- Cumplir WCAG 2.2 AA: contraste de texto 4.5:1, controles 3:1, foco visible y estados que no dependan solo del color.
- Respetar `docs/design-system.md` como referencia visual oficial del proyecto.
- Mantener consistencia mediante un sistema de diseño.
- Priorizar la legibilidad en dispositivos móviles.
- Procurar el cumplimiento de WCAG 2.2 AA.
- Implementar estados de carga, error, éxito y ausencia de datos.
- Evitar patrones engañosos de interacción.
- Optimizar el rendimiento y la accesibilidad.

### IX. Calidad y pruebas

- Mantener código limpio, modular y mantenible.
- Aplicar TypeScript en modo estricto.
- Evitar el uso injustificado de any.
- Aplicar las convenciones idiomáticas de Go.
- Mantener migraciones de base de datos versionadas.
- Implementar pruebas unitarias, de integración y end-to-end.
- Probar especialmente autenticación, autorización, aislamiento empresarial, facturación y canje de cupones.
- Probar condiciones de concurrencia.
- Verificar compilación y análisis estático.
- Utilizar datos ficticios en entornos de prueba.
- No considerar terminada una funcionalidad hasta cumplir sus criterios de aceptación.
- No integrar código con pruebas fallidas.

### X. Git Worktrees y control de versiones

El uso de Git Worktrees es obligatorio para todas las funcionalidades, correcciones,
refactorizaciones y tareas de mantenimiento.

Reglas:

- La rama main debe permanecer estable y lista para producción.
- Está prohibido desarrollar directamente sobre main.
- Cada funcionalidad debe tener una rama independiente.
- Cada rama de desarrollo debe tener su propio worktree.
- Todos los worktrees deben crearse dentro de .worktrees/ en la raíz del repositorio.
- Incluir /.worktrees/ en .gitignore.
- Excluir .worktrees/ del contexto de construcción de Docker.
- Cada agente debe trabajar exclusivamente dentro de su worktree.
- No modificar worktrees pertenecientes a otros agentes.
- No descartar cambios existentes del usuario.
- Crear ramas desde una versión actualizada de main.
- Respetar la nomenclatura de ramas generadas por Spec Kit.
- Utilizar Conventional Commits.
- Mantener commits pequeños, coherentes y verificables.
- Resolver conflictos dentro del worktree de la funcionalidad.
- Ejecutar las verificaciones antes de integrar cambios.
- Realizar merges de manera secuencial.
- No utilizar comandos destructivos sin autorización.
- No utilizar force push.
- No eliminar ramas o worktrees con cambios pendientes o no integrados.
- Aislar puertos, variables de entorno y bases de datos de desarrollo cuando existan múltiples worktrees.

Flujo obligatorio:

1. Inspeccionar el estado del repositorio.
2. Verificar los worktrees existentes.
3. Actualizar main de forma segura.
4. Crear o reutilizar una rama de funcionalidad.
5. Crear o reutilizar su worktree en .worktrees/.
6. Ejecutar Spec Kit dentro del worktree correspondiente.
7. Implementar la funcionalidad.
8. Ejecutar pruebas y verificaciones.
9. Crear los commits correspondientes.
10. Sincronizar la rama con main.
11. Resolver conflictos dentro del worktree.
12. Ejecutar nuevamente las pruebas.
13. Solicitar aprobación para integrar los cambios.
14. Realizar merge local a main.
15. Verificar nuevamente main.
16. Eliminar el worktree integrado de forma segura.
17. Eliminar la rama local integrada.
18. Informar los resultados.

El push remoto y el despliegue a producción requieren autorización expresa.

### XI. Spec-Driven Development

Utilizar GitHub Spec Kit como metodología principal de desarrollo.

Cada funcionalidad deberá contar con:

- Especificación funcional.
- Historias de usuario.
- Criterios de aceptación.
- Plan de implementación.
- Tareas verificables.
- Pruebas correspondientes.

Flujo:

1. speckit.constitution
2. speckit.specify
3. speckit.clarify
4. speckit.plan
5. speckit.tasks
6. speckit.analyze
7. speckit.implement

No implementar funcionalidades fuera de las especificaciones aprobadas.

No introducir cambios arquitectónicos importantes sin actualizar los documentos correspondientes.

Los scripts de Spec Kit deberán respetar el flujo de Git Worktrees. Cualquier adaptación deberá
preservar su compatibilidad y evitar cambios destructivos.

### XII. Infraestructura y operación

- Priorizar un único VPS Linux durante el MVP.
- Utilizar PostgreSQL en una red privada.
- No exponer la base de datos públicamente.
- Utilizar Docker Compose para servicios reproducibles.
- Utilizar Nginx para HTTPS y proxy inverso.
- Ejecutar los servicios con privilegios mínimos.
- Implementar health checks.
- Implementar logs estructurados.
- Implementar backups automáticos y externos.
- Verificar periódicamente la restauración de backups.
- Mantener entornos de desarrollo y producción separados.
- No utilizar credenciales de producción en desarrollo.
- Mantener un procedimiento documentado de despliegue y recuperación.
- Evitar servicios de pago innecesarios durante la validación comercial.

### XIII. Desarrollo incremental

- Priorizar un MVP comercialmente funcional.
- Construir funcionalidades mediante incrementos independientes.
- Evitar desarrollar características futuras sin justificación.
- Priorizar decisiones reversibles y de bajo costo operativo.
- Mantener la posibilidad de escalar cuando exista demanda real.
- Validar el modelo comercial antes de ampliar significativamente la infraestructura.

## Identidad y propósito

Club Más es una plataforma SaaS B2B2C paraguaya de beneficios corporativos y fidelización que
conecta empresas, instituciones, empleados, clientes, socios y comercios aliados.

Su propósito es ayudar a las empresas a ofrecer beneficios reales a sus colaboradores, mejorar la
fidelización de clientes y generar oportunidades comerciales para los negocios afiliados.

Club Más es una marca comercial independiente. Dployar será su proveedor tecnológico y
SERINSMAQ LAVADERO será su primer comercio aliado.

## Governance

Esta constitución prevalece sobre las decisiones de implementación incompatibles con sus
principios.

Toda excepción deberá documentarse, justificarse y aprobarse.

Los cambios deberán quedar versionados.

**Versión**: 2.2.0 | **Ratificada**: 2026-12-06 | **Última modificación**: 2026-12-14
