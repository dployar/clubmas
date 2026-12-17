package unit_test

import (
	"errors"
	"testing"

	"app/services/avatars"
)

func configGetter(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveConfigUsesEnvironmentSuffixAndRoot(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]string
		env    string
		root   string
		cloud  string
		memory bool
	}{
		{
			name: "development",
			values: map[string]string{
				"APP_ENV": "development", "CLOUDINARY_CLOUD_NAME_DEV": "devcloud",
				"CLOUDINARY_API_KEY_DEV": "devkey", "CLOUDINARY_API_SECRET_DEV": "devsecret",
			},
			env: "development", root: "nonify/development", cloud: "devcloud",
		},
		{
			name: "production",
			values: map[string]string{
				"APP_ENV": "production", "CLOUDINARY_CLOUD_NAME_PROD": "prodcloud",
				"CLOUDINARY_API_KEY_PROD": "prodkey", "CLOUDINARY_API_SECRET_PROD": "prodsecret",
			},
			env: "production", root: "nonify/production", cloud: "prodcloud",
		},
		{
			name: "staging",
			values: map[string]string{
				"APP_ENV": "staging", "CLOUDINARY_CLOUD_NAME_STAGING": "stagecloud",
				"CLOUDINARY_API_KEY_STAGING": "stagekey", "CLOUDINARY_API_SECRET_STAGING": "stagesecret",
			},
			env: "staging", root: "nonify/staging", cloud: "stagecloud",
		},
		{
			name: "legacy url",
			values: map[string]string{
				"APP_ENV": "development", "CLOUDINARY_URL": "cloudinary://key:secret@urlcloud",
			},
			env: "development", root: "nonify/development", cloud: "urlcloud",
		},
		{
			name:   "development without credentials uses memory",
			values: map[string]string{"APP_ENV": "development"},
			env:    "development", root: "nonify/development", memory: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := avatars.ResolveConfigFrom(configGetter(tc.values))
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if cfg.Environment != tc.env || cfg.RootFolder != tc.root || cfg.CloudName != tc.cloud || cfg.UseMemory != tc.memory {
				t.Fatalf("configuración inesperada: %+v", cfg)
			}
			if cfg.Driver != "cloudinary" {
				t.Fatalf("driver inesperado: %s", cfg.Driver)
			}
		})
	}
}

func TestResolveConfigRejectsInvalidConfigurations(t *testing.T) {
	cases := map[string]map[string]string{
		"root de otro entorno": {
			"APP_ENV": "development", "CLOUDINARY_ROOT_FOLDER": "nonify/production",
			"CLOUDINARY_CLOUD_NAME_DEV": "c", "CLOUDINARY_API_KEY_DEV": "k", "CLOUDINARY_API_SECRET_DEV": "s",
		},
		"memoria en producción": {
			"APP_ENV": "production", "AVATARS_DRIVER": "memory",
		},
		"producción sin credenciales": {
			"APP_ENV": "production",
		},
		"staging sin credenciales": {
			"APP_ENV": "staging",
		},
		"staging con memoria": {
			"APP_ENV": "staging", "AVATARS_DRIVER": "memory",
		},
		"credenciales parciales": {
			"APP_ENV": "development", "CLOUDINARY_CLOUD_NAME_DEV": "solo-cloud",
		},
		"APP_ENV inválido": {
			"APP_ENV": "qa", "CLOUDINARY_CLOUD_NAME_DEV": "c", "CLOUDINARY_API_KEY_DEV": "k", "CLOUDINARY_API_SECRET_DEV": "s",
		},
		"folder mode inválido": {
			"APP_ENV": "development", "CLOUDINARY_CLOUD_NAME_DEV": "c", "CLOUDINARY_API_KEY_DEV": "k", "CLOUDINARY_API_SECRET_DEV": "s",
			"CLOUDINARY_FOLDER_MODE": "nested",
		},
		"url legada inválida": {
			"APP_ENV": "development", "CLOUDINARY_URL": "not-a-cloudinary-url",
		},
	}

	for name, values := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := avatars.ResolveConfigFrom(configGetter(values)); !errors.Is(err, avatars.ErrConfiguration) {
				t.Fatalf("se esperaba ErrConfiguration, se obtuvo %v", err)
			}
		})
	}
}
