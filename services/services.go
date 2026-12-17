package services

import (
	"context"
	"strings"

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

// newAvatarService resuelve y valida la configuración al iniciar. Si Cloudinary
// está mal configurado o producción intenta usar memoria, devuelve un almacén
// de error en lugar de caer silenciosamente al almacén en memoria.
func newAvatarService(env *config.Env) *avatars.Service {
	cfg, err := avatars.ResolveConfig(env)
	if err != nil {
		return avatars.NewService(avatars.NewErrorStore(err), avatars.CloudinaryURLs{}, avatars.DefaultRootFolder)
	}

	var store avatars.Store
	switch {
	case cfg.UseMemory:
		store = avatars.NewMemoryStore(cfg.RootFolder)
	default:
		cloudinaryStore, storeErr := avatars.NewCloudinaryStoreForConfig(cfg)
		if storeErr != nil {
			store = avatars.NewErrorStore(storeErr)
		} else {
			store = cloudinaryStore
		}
	}

	urls := avatars.CloudinaryURLs{CloudName: cfg.CloudName}
	if urls.CloudName == "" {
		urls.CloudName = cloudNameFromEnv(env)
	}

	return avatars.NewService(store, urls, cfg.RootFolder)
}

// cloudNameFromEnv conserva el nombre de nube para construcciones de URL aunque
// la configuración esté incompleta; no expone credenciales.
func cloudNameFromEnv(env *config.Env) string {
	raw := strings.TrimSpace(env.String("CLOUDINARY_URL", ""))
	if _, cloud, found := strings.Cut(raw, "@"); found {
		return strings.TrimSuffix(strings.TrimSpace(cloud), "/")
	}
	for _, key := range []string{
		"CLOUDINARY_CLOUD_NAME",
		"CLOUDINARY_CLOUD_NAME_DEV",
		"CLOUDINARY_CLOUD_NAME_STAGING",
		"CLOUDINARY_CLOUD_NAME_PROD",
	} {
		if value := strings.TrimSpace(env.String(key, "")); value != "" {
			return value
		}
	}
	return ""
}
