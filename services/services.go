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
		root := rootFolderFromEnv(env)
		return avatars.NewService(avatars.NewErrorStore(err), avatars.CloudinaryURLs{}, root)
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

	urls := avatars.CloudinaryURLs{
		CloudName: cfg.CloudName,
		APIKey:    cfg.APIKey,
		APISecret: cfg.APISecret,
	}
	if urls.CloudName == "" {
		urls.CloudName = cloudNameFromEnv(env)
	}

	return avatars.NewService(store, urls, cfg.RootFolder)
}

// cloudNameFromEnv conserva el nombre de nube del entorno activo únicamente
// para construir URLs si la configuración está incompleta; nunca usa la nube
// de otro entorno y no expone credenciales.
func rootFolderFromEnv(env *config.Env) string {
	switch strings.ToLower(strings.TrimSpace(env.String("APP_ENV", "development"))) {
	case "production":
		return "nonify/production"
	case "staging":
		return "nonify/staging"
	default:
		return avatars.DefaultRootFolder
	}
}

func cloudNameFromEnv(env *config.Env) string {
	raw := strings.TrimSpace(env.String("CLOUDINARY_URL", ""))
	if _, cloud, found := strings.Cut(raw, "@"); found {
		return strings.TrimSuffix(strings.TrimSpace(cloud), "/")
	}
	suffix := "DEV"
	switch strings.ToLower(strings.TrimSpace(env.String("APP_ENV", "development"))) {
	case "production":
		suffix = "PROD"
	case "staging":
		suffix = "STAGING"
	}
	if value := strings.TrimSpace(env.String("CLOUDINARY_CLOUD_NAME_"+suffix, "")); value != "" {
		return value
	}
	return strings.TrimSpace(env.String("CLOUDINARY_CLOUD_NAME", ""))
}
