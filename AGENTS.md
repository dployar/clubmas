# AGENTS.md — Club Más

## Project Overview

Club Más is a Paraguayan B2B2C corporate benefits and customer loyalty platform.

The project connects organizations, beneficiaries and partner merchants through a digital coupon and QR redemption system.

## Technology Stack

- Laravel Go.
- Go.
- Vue 3.
- TypeScript.
- Inertia.js.
- Tailwind CSS.
- shadcn-vue.
- PostgreSQL.
- Docker Compose.
- Nginx.
- Cloudflare.
- Resend.
- GitHub.
- GitHub Spec Kit.

## Source of Truth

Before starting any task, read:

1. This AGENTS.md file.
2. .specify/memory/constitution.md.
3. The relevant feature specification.
4. The relevant implementation plan.
5. The relevant tasks document.
6. Official Laravel Go documentation.
7. Framework-provided agent instructions and skills.

Do not implement requirements that conflict with approved specifications.

## Framework Rules

- Use Laravel Go, not Laravel PHP.
- Do not confuse Laravel Go with Goravel.
- Never invent framework APIs.
- Verify APIs against the installed version.
- Prefer native framework capabilities.
- Inspect existing code before introducing new abstractions.
- Avoid unnecessary dependencies.
- Document framework limitations.
- Do not replace the approved stack without authorization.

## Mandatory Git Worktree Workflow

All development MUST use Git Worktrees.

Main branch: main.

Worktree directory: .worktrees/.

The root workspace is reserved for main and controlled integration operations.

Never implement features directly on main.

### Before Starting

- Identify the repository root.
- Run git status.
- Run git worktree list.
- Inspect existing branches.
- Identify the relevant Spec Kit feature.
- Check whether its worktree already exists.
- Reuse the existing worktree when appropriate.
- Never overwrite existing user changes.
- Never discard uncommitted changes.
- Never interfere with another agent's worktree.

### Creating a Worktree

- Ensure .worktrees/ is ignored by Git.
- Ensure .worktrees/ is excluded from Docker build contexts.
- Create feature branches from an up-to-date main.
- Preserve Spec Kit branch naming conventions.
- Create the worktree inside the repository's .worktrees/ directory.
- Do not create nested worktree directories inside other worktrees.
- Do not check out the same branch in multiple worktrees.
- Adapt Spec Kit feature creation safely when required.
- Verify the current branch and working directory before editing files.

Example:

git worktree add .worktrees/001-authentication -b 001-authentication main

If the branch already exists, attach the worktree without creating a duplicate branch, provided it is not checked out elsewhere.

### Implementation

- Work exclusively inside the assigned worktree.
- Follow the approved specification.
- Follow the approved implementation plan.
- Implement only the assigned tasks.
- Keep changes focused.
- Use isolated development databases and ports.
- Never use production credentials.
- Do not copy secrets into commits.
- Do not introduce unrelated refactoring.
- Update task status only after completing verification.

### Verification

Run the checks applicable to the installed project:

- Go formatting.
- Go static analysis.
- Go unit tests.
- Integration tests.
- Go build.
- Frontend linting.
- TypeScript type checking.
- Frontend production build.
- End-to-end tests.
- Database migration tests.
- Security checks.

Inspect the actual project commands before executing them.

Do not invent successful test results.

Do not mark a task complete when required checks fail.

### Commits

Use Conventional Commits.

Examples:

- feat(auth): implement user authentication
- feat(benefits): add benefit catalog
- feat(coupons): implement QR generation
- fix(redemption): prevent duplicate coupon redemption
- test(tenancy): verify organization isolation
- docs(deployment): document VPS deployment

Stage only files related to the assigned task.

Do not use git add indiscriminately when unrelated changes exist.

### Integration

- Ensure the worktree is clean.
- Synchronize with the latest main.
- Resolve conflicts inside the feature worktree.
- Run all required checks again.
- Request authorization before merging.
- Serialize merges when multiple agents are working.
- Merge locally into main after approval.
- Verify main after integration.
- Remove the worktree only after successful integration.
- Delete the merged local branch safely.

Never automatically push or deploy without authorization.

### Prohibited Operations

Without explicit authorization, never execute:

- git reset --hard
- git clean -fd
- git push --force
- git branch -D
- git worktree remove --force
- Destructive database operations.
- Production migrations.
- Production deployments.

## Security Requirements

- Enforce tenant isolation.
- Enforce authorization server-side.
- Validate organization membership.
- Apply least privilege.
- Protect sessions and credentials.
- Validate all external inputs.
- Never expose personal data in QR codes.
- Prevent duplicate coupon redemption.
- Use transactions for critical operations.
- Apply rate limiting.
- Avoid logging secrets or personal information.

## Coding Standards

- Follow idiomatic Go conventions.
- Use strict TypeScript.
- Avoid unjustified any types.
- Keep business logic separate from presentation.
- Prefer small, focused functions.
- Avoid premature abstractions.
- Use meaningful names.
- Maintain consistent error handling.
- Use database constraints to enforce critical invariants.
- Maintain versioned migrations.

## Frontend Standards

- Mobile-first.
- Responsive.
- Accessible.
- Spanish interface.
- Paraguayan guaraní currency.
- America/Asuncion timezone.
- Consistent design system.
- Clear loading, error, success and empty states.
- Optimize images and page performance.
- Follow the Nonify design system (`docs/design-system.md`): violet dominant, multicolor accents, light theme, AA contrast.

## Testing Standards

Critical flows must include automated tests:

- Authentication.
- Authorization.
- Tenant isolation.
- Organization membership.
- Coupon generation.
- Coupon expiration.
- Concurrent redemption.
- Duplicate redemption prevention.
- Subscription calculation.
- Billing records.

Never use production data in tests.

## Infrastructure Rules

- Target a single Linux VPS for the MVP.
- Use Docker Compose.
- Use PostgreSQL.
- Use Nginx for HTTPS and as reverse proxy.
- Keep database services private.
- Implement health checks.
- Maintain external backups.
- Keep development and production isolated.
- Do not introduce paid infrastructure without justification.

## Agent Behavior

- Work autonomously within the approved task.
- Do not request clarification for trivial implementation details.
- Request clarification for ambiguous business rules.
- Report blockers immediately.
- Do not invent requirements.
- Do not modify unrelated features.
- Do not claim completion without evidence.
- Prefer working software over unnecessary documentation.
- Keep documentation synchronized with implementation.

## Completion Report

At the end of each task, provide:

- Feature identifier.
- Branch name.
- Worktree path.
- Implemented functionality.
- Modified files.
- Database migrations.
- Tests executed.
- Test results.
- Build results.
- Commit hashes.
- Security considerations.
- Merge status.
- Worktree cleanup status.
- Pending issues.
- Blockers.

A feature is complete only when its acceptance criteria and required checks have passed.
