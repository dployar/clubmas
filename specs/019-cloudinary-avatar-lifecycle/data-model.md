# Data Model — 019

- `users.avatar_public_id`, `organizations.avatar_public_id`, `merchants.avatar_public_id` (existentes): cadena opaca; nuevos IDs `nonify/<env>/<kind>s/avatars/<32hex>`; legados `clubmas/...` o URLs se preservan.
- `avatar_cleanup_tasks`: `id`, `public_id` único, `reason`, `attempts`, `last_error`, `created_at`, `updated_at`. Sin datos personales.
- Config resuelta: `Environment`, `RootFolder`, `CloudName`, `APIKey`, `APISecret`, `Driver`, `FolderMode`, `UseMemory`.
