# Tasks: Club Más — Autenticación y cuentas

**Input**: Historia 8 de `specs/001-clubmas-mvp/spec.md` · **Rama y worktree**: `002-autenticacion`

**Dependencias**: Fases 1 y 2 del producto (`specs/001-clubmas-mvp/tasks.md`, T000 a T019, T163 y T164) completadas en la rama `001-scaffold`.

**Tareas**: T000 a T035 (Fases 1 a 3) de `specs/001-clubmas-mvp/tasks.md`, que se reproducen a continuación con sus
identificadores originales.

## Format: `[ID] [P?] [Story] Description`

## Fase 3: Historia 8 - Autenticación y cuentas (Priority: P1)

**Rama y worktree**: `002-autenticacion` · **Funcionalidad**: `specs/002-autenticacion/`

**Objetivo**: Acceso seguro por invitación, verificación de correo, recuperación de contraseña, sesiones y perfil

**Prueba independiente**: Un usuario invitado se registra, verifica su correo, inicia y cierra sesión, recupera su contraseña y actualiza su perfil; el acceso libre está bloqueado

### Tests for User Story 8

- [X] T020 [P] [US8] Prueba de acceso y cierre de sesión en `tests/feature/auth_test.go`: credenciales válidas entran, inválidas no, invitados son redirigidos a `login`
- [X] T021 [P] [US8] Prueba de límite de intentos en `tests/feature/auth_throttle_test.go`: al sexto fallo en un minuto se rechaza el intento
- [X] T022 [P] [US8] Prueba de registro solo por invitación en `tests/feature/registration_test.go`: sin token válido no se crea cuenta
- [X] T023 [P] [US8] Prueba de verificación y recuperación de correo en `tests/feature/verification_test.go`
- [X] T024 [P] [US8] Prueba de sesiones y perfil en `tests/feature/profile_test.go`

### Implementation for User Story 8

- [X] T025 [US8] Añadir `is_superadmin` a `users` en una migración nueva y en `models/user.go` según data-model.md: `users.is_superadmin`, `users.email_verified_at`, `users.remember_token`
- [X] T026 [US8] Configurar `auth.Session[models.User]`, `inertia.Middleware` con datos compartidos y cookies seguras en `bootstrap/app.go`
- [X] T027 [US8] Implementar acceso, cierre de sesión y límite de intentos en `handlers/auth/sessions.go` y las rutas `login` en `routes/web.go`
- [X] T028 [US8] Implementar registro por invitación en `handlers/auth/registrations.go` con validación de correo, nombre y contraseña
- [X] T029 [US8] Implementar las rutas `verification.notice`, `verification.verify`, `password.request` y `password.reset` en `handlers/auth/verification.go` y `handlers/auth/password_reset.go`
- [X] T030 [US8] Implementar actualización de perfil y cambio de contraseña en `handlers/auth/profile.go` según data-model.md: `users.name`, `users.email`, `users.password`
- [X] T031 [US8] Implementar consulta y cierre de otras sesiones en `handlers/auth/sessions_manage.go` usando las sesiones del driver de base de datos
- [X] T032 [P] [US8] Crear las páginas `Auth/Login.vue`, `Auth/ForgotPassword.vue`, `Auth/ResetPassword.vue`, `Auth/Register.vue` y `Auth/VerifyEmail.vue` en `resources/js/pages/`
- [X] T033 [P] [US8] Crear la página `Beneficiary/Profile.vue` con los tipos de props en `resources/js/types/profile.ts`
- [X] T034 [P] [US8] Crear los mailables de verificación y recuperación en `mails/` con vistas en `resources/views/mails/`
- [X] T035 [US8] Crear factories de usuario en `database/factories/user_factory.go`

**Punto de control**: La historia 8 funciona de forma independiente

## Dependencies & Execution Order

Orden dentro de la fase: pruebas primero (deben fallar), luego modelos, servicios, controladores
y páginas. Las tareas marcadas [P] pueden ejecutarse en paralelo.

## Implementation Strategy

Completar la fase, validarla de forma independiente según su "Prueba independiente" y los
escenarios de `specs/001-clubmas-mvp/quickstart.md`, y solicitar autorización antes de integrarla
en `main`.

## Notes

- [P] = archivos distintos, sin dependencias
- Verificar que las pruebas fallan antes de implementar
- Conventional Commits; un commit por tarea o grupo lógico
