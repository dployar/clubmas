package unit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"app/services/avatars"
	"app/tests"
)

func liveCloudinaryConfig(t *testing.T) avatars.Config {
	t.Helper()
	mode := strings.TrimSpace(os.Getenv("CLOUDINARY_LIVE_MODE"))
	if mode == "" {
		t.Skip("definir CLOUDINARY_LIVE_MODE=dev|prod-config para pruebas live")
	}
	cfg, err := avatars.ResolveConfigFrom(os.Getenv)
	if err != nil {
		t.Fatalf("configuración live inválida: %v", err)
	}
	return cfg
}

func syntheticPNG(t *testing.T, red, green, blue uint8, size int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8((int(red) + x%32) % 256),
				G: uint8((int(green) + y%32) % 256),
				B: uint8((int(blue) + (x+y)%32) % 256),
				A: 255,
			})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func httpStatus(client *http.Client, url string) (int, string) {
	request, err := http.NewRequest(http.MethodGet, url+"?cb="+time.Now().UTC().Format("150405.000"), nil)
	if err != nil {
		return 0, ""
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, ""
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	return response.StatusCode, response.Header.Get("Content-Type")
}

// TestLiveCloudinaryDevLifecycle usa exclusivamente credenciales de desarrollo
// (.env) con una imagen sintética. No toca producción.
func TestLiveCloudinaryDevLifecycle(t *testing.T) {
	if os.Getenv("CLOUDINARY_LIVE_MODE") != "dev" {
		t.Skip("solo con CLOUDINARY_LIVE_MODE=dev")
	}
	cfg, err := avatars.ResolveConfigFrom(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Environment != "development" || cfg.RootFolder != "nonify/development" {
		t.Fatalf("la prueba live solo permite desarrollo; entorno=%s raíz=%s", cfg.Environment, cfg.RootFolder)
	}

	store, err := avatars.NewCloudinaryStoreForConfig(cfg)
	if err != nil {
		t.Fatalf("no se pudo crear el store: %v", err)
	}
	liveURLs := avatars.CloudinaryURLs{CloudName: cfg.CloudName, APIKey: cfg.APIKey, APISecret: cfg.APISecret}
	service := avatars.NewService(store, liveURLs, cfg.RootFolder)
	client := tests.New(t)
	target := avatars.Target{Kind: avatars.KindUser, ID: 0, Name: "Prueba sintética"}

	var created, replaced string
	defer func() {
		// Limpieza defensiva de recursos de prueba si una aserción falla.
		for _, id := range []string{created, replaced} {
			if id != "" {
				_ = store.Delete(context.Background(), id)
			}
		}
	}()

	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"sintetica-1.png", syntheticPNG(t, 40, 120, 200, 96)}, func(publicID string) error {
		created = publicID
		return nil
	}); err != nil {
		t.Fatalf("falló la subida a development: %v", err)
	}
	if matched, _ := regexp.MatchString(`^nonify/development/users/avatars/[0-9a-f]{32}$`, created); !matched {
		t.Fatalf("public_id con estructura inesperada: %s", created)
	}
	status, folder, assetFolder := adminResourceMeta(t, cfg, created)
	if status != http.StatusOK {
		t.Fatalf("no se pudo leer el recurso recién creado por Admin API: status=%d", status)
	}
	if folder != "nonify/development/users/avatars" && assetFolder != "nonify/development/users/avatars" {
		t.Fatalf("carpeta remota inesperada: folder=%q asset_folder=%q", folder, assetFolder)
	}
	t.Logf("estructura Cloudinary verificada: public_id=%s carpeta=nonify/development/users/avatars", created)

	httpClient := &http.Client{Timeout: 20 * time.Second}
	for _, size := range []avatars.Size{avatars.SizeSmall, avatars.SizeMedium, avatars.SizeLarge} {
		signed := liveURLs.SignedURL(created, size)
		if !strings.Contains(signed, "/image/authenticated/s--") {
			t.Fatalf("la entrega de usuario debe ser autenticada y firmada: %q", signed)
		}
		status, contentType := httpStatus(httpClient, signed)
		if status != http.StatusOK || !strings.HasPrefix(contentType, "image/") {
			t.Fatalf("lectura/transformación %s falló: status=%d content-type=%q", size, status, contentType)
		}
		if publicStatus, _ := httpStatus(httpClient, avatars.CloudinaryURLs{CloudName: cfg.CloudName}.URL(created, size)); publicStatus == http.StatusOK {
			t.Fatalf("el recurso authenticated no debe ser accesible por URL pública sin firma: %s", created)
		}
	}

	if err := service.Set(client.Context(), avatars.Acting{}, target, created, bytesFile{"sintetica-2.png", syntheticPNG(t, 220, 80, 40, 96)}, func(publicID string) error {
		replaced = publicID
		return nil
	}); err != nil {
		t.Fatalf("falló el reemplazo en development: %v", err)
	}
	if replaced == "" || replaced == created {
		t.Fatal("el reemplazo debe generar un public_id nuevo")
	}
	// La entrega del anterior debe quedar inválida tras la eliminación; la
	// invalidación de CDN puede tardar unos segundos.
	waitUntilDeleted(t, httpClient, liveURLs.SignedURL(created, avatars.SizeSmall), "la imagen anterior")

	if err := service.Clear(client.Context(), avatars.Acting{}, target, replaced, func(string) error { return nil }); err != nil {
		t.Fatalf("falló la eliminación en development: %v", err)
	}
	waitUntilDeleted(t, httpClient, liveURLs.SignedURL(replaced, avatars.SizeSmall), "la imagen eliminada")
	replaced = ""
	created = ""

	// Aislamiento: un public_id de producción nunca se elimina desde desarrollo.
	if err := store.Delete(client.Context(), "nonify/production/users/avatars/ajeno"); !errors.Is(err, avatars.ErrOutsideEnvironment) {
		t.Fatalf("se esperaba ErrOutsideEnvironment, se obtuvo %v", err)
	}
}

func TestLiveCloudinaryProductionConfigOnly(t *testing.T) {
	if os.Getenv("CLOUDINARY_LIVE_MODE") != "prod-config" {
		t.Skip("solo con CLOUDINARY_LIVE_MODE=prod-config")
	}
	cfg := liveCloudinaryConfig(t)
	if cfg.Environment != "production" || cfg.RootFolder != "nonify/production" {
		t.Fatalf("configuración de producción inesperada: entorno=%s raíz=%s", cfg.Environment, cfg.RootFolder)
	}
	if cfg.UseMemory || cfg.CloudName == "" || cfg.APIKey == "" || cfg.APISecret == "" {
		t.Fatalf("producción debe tener credenciales completas y no usar memoria")
	}
	// Solo se valida configuración en memoria; no se construye cliente ni se
	// realizan peticiones a Cloudinary.
}

func waitUntilDeleted(t *testing.T, client *http.Client, url, label string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	status := 0
	for time.Now().Before(deadline) {
		status, _ = httpStatus(client, url)
		if status != http.StatusOK {
			return
		}
		time.Sleep(1500 * time.Millisecond)
	}
	t.Fatalf("%s sigue entregándose tras 20s (status=%d)", label, status)
}

func adminResourceMeta(t *testing.T, cfg avatars.Config, publicID string) (int, string, string) {
	t.Helper()
	endpoint := "https://api.cloudinary.com/v1_1/" + url.PathEscape(cfg.CloudName) + "/resources/image/authenticated/" + url.PathEscape(publicID)
	request, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.SetBasicAuth(cfg.APIKey, cfg.APISecret)
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(request)
	if err != nil {
		t.Fatalf("consulta Admin API falló: %v", err)
	}
	defer response.Body.Close()
	var payload struct {
		PublicID    string `json:"public_id"`
		Folder      string `json:"folder"`
		AssetFolder string `json:"asset_folder"`
	}
	if response.StatusCode == http.StatusOK {
		if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil {
			t.Fatalf("respuesta Admin API inválida: %v", err)
		}
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	return response.StatusCode, payload.Folder, payload.AssetFolder
}
