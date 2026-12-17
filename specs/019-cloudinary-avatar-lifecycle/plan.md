# Implementation Plan — 019 Cloudinary Avatar Lifecycle

## Technical Context
- Go 1.27.5, Laravel Go v0.2.0, Vue 3 strict TS, Inertia, PostgreSQL, Cloudinary Go SDK v2.16.1, Playwright.
- **Config**: `services/avatars/config.go` resolves `AVATARS_DRIVER`, `CLOUDINARY_ROOT_FOLDER`, credentials from suffixed env (`_DEV`, `_STAGING`, `_PROD`) or base names or legacy `CLOUDINARY_URL`. Validates folder matches `APP_ENV`. Production forbids memory; partial/invalid credentials yield an error store, never memory.
- **Folders**: `Target.Folder()` -> `{root}/{kind}s/avatars`, public_id = folder + `/` + crypto random 32 hex. Root defaults `nonify/development|staging|production`.
- **Store**: Cloudinary upload uses `PublicID`, `Folder` (dynamic; `AssetFolder` when `CLOUDINARY_FOLDER_MODE=fixed`), `Overwrite=false`, allowed formats; Delete guards prefix root before Destroy+Invalidate.
- **Validation/processing**: app reads ≤2 MB, detects real MIME JPEG/PNG/WebP, decodes config with max dimensions 4096×4096 / 16 MP; JPEG/PNG re-encoded to strip EXIF; WebP delivered with `fl_strip_profile`. Rejects SVG/executables/spoofed MIME.
- **Service**: optimistic save (handlers compare previous `avatar_public_id`), cleanup of new on save failure, delete-old only if under env root, failed deletions recorded in `avatar_cleanup_tasks` and retried via queued job with idempotent handling. Legacy `clubmas/...` preserved.
- **Data**: migration `2026_12_17_000000_create_avatar_cleanup_tasks_table`; model `models.AvatarCleanupTask`.
- **UI**: Avatar.vue supports preview; AvatarField.vue adds preview/loading/retry/confirm delete/accessible keyboard controls.
- **CSP**: report-only img-src adds `https://res.cloudinary.com`.
- **Tests**: unit config/image/folder/URL; integration service retries/isolation; feature CRUD/permissions/concurrency; E2E mobile + screenshots; live opt-in test using dev env only.

## Files
- `services/avatars/{config,process,cleanup,store,service,avatar,memory,url}.go`
- `services/services.go`, `handlers/{auth,organization,merchant,admin}/avatar.go`
- `database/migrations/2026_12_17_000000_create_avatar_cleanup_tasks_table.go`, `migrations.go`, `models/avatar_cleanup_task.go`
- `commands/avatars_reconcile.go`, `commands/commands.go`, `jobs/jobs.go`
- `middleware/security_headers.go`, `resources/js/components/{Avatar,AvatarField}.vue`, `resources/js/types/avatar.ts`
- `tests/...`, `docs/avatares.md`, `.env.example`, CI env memory, legal provider/treatment docs (draft only).

## Constitution Check
- Worktree isolated; no secrets committed; multi-tenant authorization preserved; tests cover critical flows; no brand/stack changes; no production writes. Pass.
