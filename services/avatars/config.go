package avatars

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/config"
)

// ErrConfiguration indica una configuración de avatares inválida o incompleta.
var ErrConfiguration = errors.New("configuración de avatares inválida")

// ErrOutsideEnvironment indica un intento de operar sobre un recurso de otro entorno.
var ErrOutsideEnvironment = errors.New("el recurso pertenece a otro entorno")

// Config es la configuración validada del servicio de avatares.
type Config struct {
	Environment string
	RootFolder  string
	CloudName   string
	APIKey      string
	APISecret   string
	Driver      string
	FolderMode  string
	UseMemory   bool
}

// ResolveConfig lee la configuración del entorno de Laravel.
func ResolveConfig(env *config.Env) (Config, error) {
	return ResolveConfigFrom(func(key string) string {
		return env.String(key, "")
	})
}

// ResolveConfigFrom resuelve y valida la configuración a partir de un getter.
// Es determinística y comprobable sin credenciales reales.
func ResolveConfigFrom(get func(string) string) (Config, error) {
	rawEnv := strings.ToLower(strings.TrimSpace(get("APP_ENV")))
	environment, ok := normalizeEnvironment(rawEnv)
	if !ok {
		return Config{}, fmt.Errorf("%w: APP_ENV %q no soportado", ErrConfiguration, rawEnv)
	}

	expectedRoot := "nonify/" + environment
	root := strings.Trim(strings.TrimSpace(get("CLOUDINARY_ROOT_FOLDER")), "/")
	if root == "" {
		root = expectedRoot
	}
	if root != expectedRoot {
		return Config{}, fmt.Errorf("%w: CLOUDINARY_ROOT_FOLDER %q no corresponde al entorno %q", ErrConfiguration, root, environment)
	}

	driver := strings.ToLower(strings.TrimSpace(get("AVATARS_DRIVER")))
	if driver == "" {
		driver = "cloudinary"
	}
	folderMode := strings.ToLower(strings.TrimSpace(get("CLOUDINARY_FOLDER_MODE")))
	if folderMode == "" {
		folderMode = "dynamic"
	}
	if folderMode != "dynamic" && folderMode != "fixed" {
		return Config{}, fmt.Errorf("%w: CLOUDINARY_FOLDER_MODE %q no soportado", ErrConfiguration, folderMode)
	}

	cfg := Config{
		Environment: environment,
		RootFolder:  root,
		Driver:      driver,
		FolderMode:  folderMode,
	}

	if driver == "memory" {
		if environment == "production" || environment == "staging" || rawEnv == "production" || rawEnv == "staging" {
			return Config{}, fmt.Errorf("%w: el almacenamiento en memoria no está permitido en %s", ErrConfiguration, environment)
		}
		cfg.UseMemory = true
		return cfg, nil
	}
	if driver != "cloudinary" {
		return Config{}, fmt.Errorf("%w: AVATARS_DRIVER %q no soportado", ErrConfiguration, driver)
	}

	suffix := environmentSuffix(environment)
	cloudName := firstNonEmpty(get("CLOUDINARY_CLOUD_NAME_"+suffix), get("CLOUDINARY_CLOUD_NAME"))
	apiKey := firstNonEmpty(get("CLOUDINARY_API_KEY_"+suffix), get("CLOUDINARY_API_KEY"))
	apiSecret := firstNonEmpty(get("CLOUDINARY_API_SECRET_"+suffix), get("CLOUDINARY_API_SECRET"))
	legacyURL := strings.TrimSpace(get("CLOUDINARY_URL"))

	// Si existen variables de credenciales, deben estar completas. No se
	// permite caer silenciosamente a memoria con credenciales parciales.
	anySet := cloudName != "" || apiKey != "" || apiSecret != "" || legacyURL != ""
	if !anySet {
		if environment == "production" || environment == "staging" || rawEnv == "production" || rawEnv == "staging" {
			return Config{}, fmt.Errorf("%w: faltan credenciales de Cloudinary en %s", ErrConfiguration, environment)
		}
		// Solo desarrollo/pruebas sin credenciales pueden usar almacén simulado.
		cfg.UseMemory = true
		return cfg, nil
	}

	if legacyURL != "" && (cloudName == "" || apiKey == "" || apiSecret == "") {
		parsed, err := url.Parse(legacyURL)
		if err != nil || parsed.Scheme != "cloudinary" || parsed.User == nil || parsed.Host == "" {
			return Config{}, fmt.Errorf("%w: CLOUDINARY_URL inválida", ErrConfiguration)
		}
		apiKey = parsed.User.Username()
		if secret, has := parsed.User.Password(); has {
			apiSecret = secret
		}
		cloudName = parsed.Host
	}

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return Config{}, fmt.Errorf("%w: credenciales de Cloudinary incompletas", ErrConfiguration)
	}

	cfg.CloudName = cloudName
	cfg.APIKey = apiKey
	cfg.APISecret = apiSecret

	return cfg, nil
}

func normalizeEnvironment(raw string) (string, bool) {
	switch raw {
	case "production":
		return "production", true
	case "staging":
		return "staging", true
	case "development", "local", "testing", "test", "":
		return "development", true
	default:
		return "", false
	}
}

func environmentSuffix(environment string) string {
	switch environment {
	case "production":
		return "PROD"
	case "staging":
		return "STAGING"
	default:
		return "DEV"
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}

	return ""
}
