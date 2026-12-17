# Quickstart — 019

1. Desarrollo: `.env` con `APP_ENV=development`, `CLOUDINARY_*_DEV` y raíz por defecto `nonify/development`. Subir/eliminar desde `/app/profile`, `/organization`, `/merchant/profile` o admin.
2. Producción: `.env.prod` con `APP_ENV=production`, `CLOUDINARY_*_PROD`, raíz `nonify/production`; nunca `AVATARS_DRIVER=memory`.
3. Prueba real controlada (solo dev): exportar variables de `.env`, `CLOUDINARY_LIVE_MODE=dev go test ./tests/integration -run TestLiveCloudinaryDevLifecycle -v`; usar imagen sintética; los recursos se eliminan.
4. Verificación prod sin escritura: exportar `.env.prod`, `CLOUDINARY_LIVE_MODE=prod-config go test ./tests/integration -run TestLiveCloudinaryProductionConfigOnly -v`.
5. Reconciliación: `go run . avatars:reconcile` (dry-run, sin borrar).
