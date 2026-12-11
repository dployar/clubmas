# ADR 0001: Laravel for Go en versión beta

- **Estado**: Aceptado
- **Fecha**: 2026-12-11
- **Contexto**: Club Más usa Laravel for Go (`go.laravel.com`) como framework principal.

## Decisión

Fijamos la versión del framework en `go.mod` y la actualizamos solo de forma deliberada. El
framework está en beta, así que una actualización puede traer cambios incompatibles.

## Limitaciones conocidas

- No hay rollback de migraciones: los cambios se hacen con migraciones nuevas hacia adelante.
- El planificador evalúa las tareas en UTC; la hora local de Paraguay se calcula con
  `America/Asuncion` cuando hace falta.
- Un nombre de columna inexistente en una consulta provoca pánico en tiempo de ejecución: nunca
  se pasan nombres de columna provenientes del usuario sin una lista permitida.
- Inertia solo funciona en rutas del grupo `web`.
- El framework está en beta: hay que fijar la versión y revisar cambios incompatibles al
  actualizar.

## Procedimiento de actualización

1. Leer las notas de la versión nueva y las guías de actualización del módulo.
2. Crear un worktree para la actualización.
3. Ejecutar `go get go.laravel.com@<versión>` y revisar el diff de `go.mod`/`go.sum`.
4. Leer los documentos incluidos en `go.laravel.com@<versión>/docs` para las APIs que usa el
   proyecto.
5. Ejecutar `gofmt`, `go vet ./...`, `go build ./...` y `go test ./...` contra PostgreSQL.
6. Ejecutar `bun run types:check` y `bun run build`.
7. Probar los escenarios de `specs/001-clubmas-mvp/quickstart.md`.
8. Solicitar autorización antes de fusionar y desplegar.
