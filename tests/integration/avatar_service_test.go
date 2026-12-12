package unit_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
	"time"

	"app/services/avatars"
	"app/tests"
)

// memoryFile es un archivo en memoria para las pruebas del servicio.
type memoryFile struct {
	content []byte
}

func (m memoryFile) Name() string {
	return "avatar.png"
}

func (m memoryFile) Open() (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(m.content)), nil
}

// pngFile arma un archivo con una imagen PNG válida.
func pngFile(t *testing.T) avatars.File {
	t.Helper()

	file := image.NewRGBA(image.Rect(0, 0, 2, 2))
	file.Set(0, 0, color.RGBA{R: 26, G: 122, B: 61, A: 255})

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, file); err != nil {
		t.Fatal(err)
	}

	return memoryFile{content: buffer.Bytes()}
}

func TestAvatarServiceSetAndClear(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore()
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "clubmas"})
	target := avatars.Target{Kind: avatars.KindUser, ID: 42, Name: "Ana Benítez"}

	var saved string
	start := time.Now()
	err := service.Set(client.Context(), avatars.Acting{}, target, "", pngFile(t), func(publicID string) error {
		saved = publicID
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("la subida tardó %s, el objetivo es menos de 5 s", elapsed)
	}

	if saved == "" {
		t.Fatal("se esperaba un public_id guardado")
	}
	if !store.Has(saved) {
		t.Fatal("la imagen subida debe quedar en el almacén")
	}

	avatar := service.Build(target, saved)
	if !avatar.HasImage {
		t.Fatal("el avatar debería tener imagen")
	}
	if avatar.Initials != "AB" {
		t.Fatalf("iniciales = %q, se esperaban AB", avatar.Initials)
	}
	if len(avatar.URLs) != 3 {
		t.Fatalf("se esperaban 3 tamaños, se obtuvieron %d", len(avatar.URLs))
	}

	if err := service.Clear(client.Context(), avatars.Acting{}, target, saved, func(publicID string) error {
		saved = publicID
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if saved != "" {
		t.Fatalf("la baja debe limpiar el public_id, quedó %q", saved)
	}
	if store.Has(avatar.PublicID) {
		t.Fatal("la imagen debería haberse borrado del almacén")
	}

	empty := service.Build(target, "")
	if empty.HasImage || empty.Initials != "AB" || len(empty.URLs) != 0 {
		t.Fatalf("el avatar sin imagen debe usar solo iniciales: %+v", empty)
	}
}

func TestAvatarServiceKeepsPreviousWhenUploadFails(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore()
	store.FailUpload = true

	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "clubmas"})
	target := avatars.Target{Kind: avatars.KindOrganization, ID: 5, Name: "Tech Paraguay"}

	called := false
	err := service.Set(client.Context(), avatars.Acting{}, target, "clubmas/organizations/5/viejo", pngFile(t), func(string) error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatal("se esperaba un error de subida")
	}
	if called {
		t.Fatal("no debe persistirse un cambio cuando la subida falla")
	}
	if len(store.Deleted()) != 0 {
		t.Fatal("no debe borrarse el avatar previo cuando la subida falla")
	}
}
