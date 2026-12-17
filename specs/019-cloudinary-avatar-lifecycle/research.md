# Research — 019 Cloudinary Avatar Lifecycle

- `.env` y `.env.prod` usan `CLOUDINARY_*_DEV` y `CLOUDINARY_*_PROD`; no existía `CLOUDINARY_URL`. Se resuelve por sufijo de entorno con fallback al formato legado.
- Cloudinary SDK v2.16.1 soporta `Folder` y `AssetFolder`; se expone `CLOUDINARY_FOLDER_MODE=dynamic|fixed`.
- `public_id` legado `clubmas/...` se conserva para lectura; no se elimina ni migra automáticamente.
- `golang.org/x/image/webp` permite validar WebP; JPEG/PNG se re-codifican para eliminar EXIF. WebP se entrega con `fl_strip_profile`.
- Se reutilizan endpoints existentes y se agrega `avatar_cleanup_tasks` + job/command para reintentos y reconciliación dry-run.
