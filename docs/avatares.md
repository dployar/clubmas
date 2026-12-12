# Avatares de entidades (Cloudinary)

Documenta cómo funciona la gestión de imágenes de usuarios, organizaciones y comercios.

## Configuración

Variable de entorno (nunca en el repositorio):

```
CLOUDINARY_URL=cloudinary://{api_key}:{api_secret}@{cloud_name}
```

- `AVATARS_DRIVER=cloudinary` (por defecto) usa el SDK oficial de Cloudinary.
- `AVATARS_DRIVER=memory` o `CLOUDINARY_URL` vacío usan un almacén en memoria: sirve para desarrollo y pruebas, no persiste entre procesos y **no debe usarse en producción**.

## Modelo

Solo se guarda el identificador público en `users.avatar_public_id`, `organizations.avatar_public_id` y `merchants.avatar_public_id`. Las imágenes se entregan transformadas (`c_fill,g_face,w_N,h_N,f_auto,q_auto`) en tres tamaños: `sm` (40 px), `md` (96 px) y `lg` (256 px).

## Endpoints

| Entidad | Subida | Baja |
|---------|--------|------|
| Usuario | `POST /app/profile/avatar` | `DELETE /app/profile/avatar` |
| Organización | `POST /organization/avatar` | `DELETE /organization/avatar` |
| Comercio | `POST /merchant/avatar` | `DELETE /merchant/avatar` |
| Superadmin | `POST/DELETE /admin/organizations/{organization}/avatar` | `POST/DELETE /admin/merchants/{merchant}/avatar` |

## Reglas

- JPEG, PNG o WebP de hasta 2 MB; el tipo se valida por contenido.
- Si la subida falla, la entidad conserva su avatar anterior.
- Al reemplazar se borra la imagen anterior (best effort).
- La imagen de organización nunca se expone en páginas públicas; la del comercio sí.
- Cada cambio se registra en `audit_logs` (`avatar.updated`, `avatar.removed`).

## Componentes de interfaz

- `resources/js/components/Avatar.vue`: muestra la imagen o las iniciales con tamaño reservado (sin layout shift).
- `resources/js/components/AvatarField.vue`: bloque de subida y baja reutilizable.
