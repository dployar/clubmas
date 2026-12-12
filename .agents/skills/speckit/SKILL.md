---
name: speckit
description: Run GitHub Spec Kit in Club Más. Use when asked for a Spec Kit phase such as specify, clarify, plan, tasks, analyze, checklist, converge, implement, or constitution, including requests written as speckit.specify or /speckit.specify.
---

# Spec Kit en Club Más

## Elegir la fase

En `$speckit <fase> [argumentos]`, el primer término es la fase. Aceptá también
`speckit.<fase>` o `/speckit.<fase>` escritos en el mensaje como pedidos de la
misma fase. Las fases disponibles son `specify`, `clarify`, `plan`, `tasks`,
`analyze`, `checklist`, `converge`, `implement` y `constitution`. Si el pedido
no identifica una fase y el objetivo no permite inferirla, preguntá qué
entregable necesita el usuario.

Desde la raíz del worktree, leé `.opencode/commands/speckit.<fase>.md` y
seguí su procedimiento. Los argumentos del usuario son `$ARGUMENTS`. Tratá
los `handoffs` como fases sugeridas. Ejecutá solo la fase pedida. Si el
procedimiento refiere a otra fase, indicá cómo invocarla con `$speckit`.
Usá los scripts y las plantillas versionados en `.specify/`.

## Resolver el worktree y la feature

- Leé `AGENTS.md` y `.specify/memory/constitution.md`. Identificá el worktree
  con `git rev-parse --show-toplevel` y comprobá su rama y estado. La raíz
  de trabajo para los scripts es la del worktree elegido.
- Para continuar una feature, localizá su worktree con `git worktree list`.
  Usá su `.specify/feature.json` y comprobá que contiene la feature pedida
  antes de correr scripts que escriban archivos. Si se nombra el piloto
  corporativo existente, resolvé `013-piloto-corporativo-paraguay` en su
  worktree cuando esté disponible.
- Para un `specify` nuevo, calculá el siguiente número como uno más que el
  mayor prefijo numérico de las ramas locales y remotas conocidas y de las
  carpetas `specs/` en los worktrees existentes. Confirmá el nombre y la
  ruta con `create-new-feature.sh --json --dry-run --number <número>`.
  Usá el mismo nombre de rama y directorio para todo el flujo. Creá o reutilizá
  el worktree correspondiente bajo `.worktrees/` del checkout principal
  según `AGENTS.md`. Luego generá los documentos y actualizá
  `.specify/feature.json` dentro de ese worktree. Si un hook de creación
  de rama cambiaría el checkout principal, aplicá su creación de rama
  mediante `git worktree add`, conforme a la constitución.
- En modo Plan o si el usuario pide solo una inspección, limitate a lecturas,
  resolución de plantillas y pruebas en seco. Para resolver una feature
  existente en modo de solo lectura, consultá su `.specify/feature.json`
  directamente. `setup-plan.sh` puede crear archivos.
