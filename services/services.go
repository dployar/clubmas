package services

import (
	"context"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/avatars"
)

// Services agrupa los servicios de la aplicación.
type Services struct {
	avatars *avatars.Service
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		avatars: newAvatarService(env),
	}
}

// Avatars devuelve el servicio de avatares de entidades.
func (s *Services) Avatars() *avatars.Service {
	return s.avatars
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

var (
	avatarOnce    sync.Once
	avatarService *avatars.Service
)

// newAvatarService construye el servicio una sola vez. Sin CLOUDINARY_URL usa
// un almacén en memoria, útil para desarrollo y pruebas sin credenciales.
func newAvatarService(env *config.Env) *avatars.Service {
	avatarOnce.Do(func() {
		cloudinaryURL := strings.TrimSpace(env.String("CLOUDINARY_URL", ""))
		cloudName := cloudNameFrom(cloudinaryURL)

		var store avatars.Store = avatars.NewMemoryStore()
		if cloudinaryURL != "" && env.String("AVATARS_DRIVER", "cloudinary") != "memory" {
			if cloudinaryStore, err := avatars.NewCloudinaryStore(cloudinaryURL); err == nil {
				store = cloudinaryStore
			}
		}

		avatarService = avatars.NewService(store, avatars.CloudinaryURLs{CloudName: cloudName})
	})

	return avatarService
}

// cloudNameFrom extrae el cloud_name de una URL cloudinary://key:secret@cloud.
func cloudNameFrom(cloudinaryURL string) string {
	if cloudinaryURL == "" {
		return ""
	}

	_, cloud, found := strings.Cut(cloudinaryURL, "@")
	if !found {
		return ""
	}

	return strings.TrimSuffix(strings.TrimSpace(cloud), "/")
}
