package unit_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"testing"

	"app/database/factories"
	"app/services/avatars"
	"app/tests"
)

type bytesFile struct {
	name string
	data []byte
}

func (f bytesFile) Name() string                 { return f.name }
func (f bytesFile) Open() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(f.data)), nil }

func encodePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 10, G: 120, B: 80, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func encodeJPEGWithExif(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	img.Set(1, 1, color.RGBA{R: 200, G: 60, B: 20, A: 255})
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	data := buffer.Bytes()
	payload := []byte("Exif\x00\x00GPS-secret")
	segment := append([]byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	out := append([]byte{}, data[:2]...)
	out = append(out, segment...)
	out = append(out, data[2:]...)
	return out
}

func TestPrepareImageStripsExifFromJPEG(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore()
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "cloud"})
	target := avatars.Target{Kind: avatars.KindUser, ID: 1, Name: "Ana"}
	var saved string
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"foto.jpg", encodeJPEGWithExif(t)}, func(publicID string) error {
		saved = publicID
		return nil
	}); err != nil {
		t.Fatalf("error: %v", err)
	}
	if saved == "" {
		t.Fatal("se esperaba guardar un public_id")
	}
	if bytes.Contains(store.LastUpload(), []byte("Exif")) || bytes.Contains(store.LastUpload(), []byte("GPS-secret")) {
		t.Fatal("el EXIF debe eliminarse antes de almacenar el JPEG")
	}
}

func TestMemoryStoreRejectsForeignEnvironmentDeletion(t *testing.T) {
	store := avatars.NewMemoryStore("nonify/development")
	request := bytesFile{"foto.png", encodePNG(t, 8, 8)}
	target := avatars.Target{Kind: avatars.KindUser, ID: 1, Name: "Ana", RootFolder: "nonify/development"}
	publicID, err := store.Upload(t.Context(), target, request)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(t.Context(), "nonify/production/users/avatars/ajeno"); err == nil {
		t.Fatal("no debe permitir borrar un recurso de otro entorno")
	}
	if err := store.Delete(t.Context(), "clubmas/users/1/legado"); err == nil {
		t.Fatal("no debe permitir borrar un recurso legado")
	}
	if err := store.Delete(t.Context(), "nonify/development/../production/users/avatars/x"); err == nil {
		t.Fatal("no debe permitir traversal entre entornos")
	}
	if err := store.Delete(t.Context(), publicID); err != nil {
		t.Fatalf("debe borrar el recurso propio: %v", err)
	}
}

func TestInvalidImageRejected(t *testing.T) {
	client := tests.New(t)
	service := avatars.NewService(avatars.NewMemoryStore(), avatars.CloudinaryURLs{CloudName: "cloud"})
	target := avatars.Target{Kind: avatars.KindUser, ID: 1, Name: "Ana"}
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"fake.png", []byte("esto no es una imagen")}, func(string) error { return nil }); err == nil {
		t.Fatal("debe rechazar contenido no imagen")
	}
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"logo.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}, func(string) error { return nil }); err == nil {
		t.Fatal("debe rechazar SVG")
	}
	tooWide := encodePNG(t, 4097, 1)
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"grande.png", tooWide}, func(string) error { return nil }); err == nil {
		t.Fatal("debe rechazar dimensiones excesivas")
	}
	big := bytes.Repeat([]byte{0x00}, 2*1024*1024+1)
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", bytesFile{"grande.png", big}, func(string) error { return nil }); err == nil {
		t.Fatal("debe rechazar archivos mayores a 2 MB")
	}
}

func TestCloudinaryTransformationUsesFaceOnlyForUsers(t *testing.T) {
	builder := avatars.CloudinaryURLs{CloudName: "cloud"}
	userURL := builder.URL("nonify/development/users/avatars/abc", avatars.SizeMedium)
	orgURL := builder.URL("nonify/development/organizations/avatars/def", avatars.SizeMedium)
	if !bytes.Contains([]byte(userURL), []byte("g_face")) {
		t.Fatalf("usuarios deben usar detección de rostro: %s", userURL)
	}
	if bytes.Contains([]byte(orgURL), []byte("g_face")) {
		t.Fatalf("organizaciones no deben usar detección de rostro: %s", orgURL)
	}
	for _, url := range []string{userURL, orgURL} {
		for _, part := range []string{"w_96", "h_96", "f_auto", "q_auto", "fl_strip_profile"} {
			if !bytes.Contains([]byte(url), []byte(part)) {
				t.Fatalf("URL %s no contiene %s", url, part)
			}
		}
	}
}

func TestServicePreservesLegacyAndForeignAvatars(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore("nonify/development")
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "cloud"}, "nonify/development")
	target := avatars.Target{Kind: avatars.KindUser, ID: 9, Name: "Ana"}

	for _, previous := range []string{"clubmas/users/9/legado", "nonify/production/users/avatars/ajeno"} {
		if err := service.Set(client.Context(), avatars.Acting{}, target, previous, bytesFile{"foto.png", encodePNG(t, 8, 8)}, func(string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	for _, publicID := range store.Deleted() {
		if publicID == "clubmas/users/9/legado" || publicID == "nonify/production/users/avatars/ajeno" {
			t.Fatalf("no debe borrar recursos legados o de otro entorno: %s", publicID)
		}
	}
}

func TestFailedDeletionCreatesPersistentRetryTask(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore("nonify/development")
	store.FailDelete = true
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "cloud"}, "nonify/development")
	target := avatars.Target{Kind: avatars.KindMerchant, ID: 4, Name: "Café"}

	previous, err := store.Upload(client.Context(), target, bytesFile{"foto.png", encodePNG(t, 8, 8)})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Clear(client.Context(), avatars.Acting{}, target, previous, func(string) error { return nil }); err != nil {
		t.Fatalf("la baja no debe fallar por el proveedor: %v", err)
	}

	tasks, err := avatars.PendingCleanupTasks(client.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, task := range tasks {
		if task.PublicID == previous {
			found = true
		}
	}
	if !found {
		t.Fatalf("se esperaba una tarea de limpieza para %s", previous)
	}

	store.FailDelete = false
	if err := service.RetryCleanup(client.Context(), previous); err != nil {
		t.Fatalf("el reintento debe completarse: %v", err)
	}
	tasks, err = avatars.PendingCleanupTasks(client.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if task.PublicID == previous {
			t.Fatal("la tarea debe eliminarse tras el reintento exitoso")
		}
	}
}

func TestConcurrentReplacementRejectsStaleReference(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := avatars.SaveConditional(client.Context(), "users", user.ID, "", "nonify/development/users/avatars/primero"); err != nil {
		t.Fatal(err)
	}
	if err := avatars.SaveConditional(client.Context(), "users", user.ID, "nonify/development/users/avatars/primero", "nonify/development/users/avatars/segundo"); err != nil {
		t.Fatal(err)
	}
	if err := avatars.SaveConditional(client.Context(), "users", user.ID, "nonify/development/users/avatars/primero", "nonify/development/users/avatars/tercero"); !errors.Is(err, avatars.ErrConflict) {
		t.Fatalf("se esperaba ErrConflict, se obtuvo %v", err)
	}

	// Con el servicio, una persistencia obsoleta limpia la imagen nueva.
	store := avatars.NewMemoryStore("nonify/development")
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "cloud"}, "nonify/development")
	var uploaded string
	err := service.Set(client.Context(), avatars.Acting{}, avatars.Target{Kind: avatars.KindUser, ID: user.ID, Name: user.Name}, "nonify/development/users/avatars/obsoleto", bytesFile{"foto.png", encodePNG(t, 8, 8)}, func(publicID string) error {
		uploaded = publicID
		return avatars.SaveConditional(client.Context(), "users", user.ID, "nonify/development/users/avatars/obsoleto", publicID)
	})
	if !errors.Is(err, avatars.ErrConflict) {
		t.Fatalf("se esperaba conflicto: %v", err)
	}
	if uploaded == "" || store.Has(uploaded) {
		t.Fatal("la imagen nueva debe limpiarse si falla la persistencia")
	}
}

func TestReconcileReportIsReadOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := avatars.SaveConditional(client.Context(), "users", user.ID, "", "clubmas/users/1/legado"); err != nil {
		t.Fatal(err)
	}
	service := avatars.NewService(avatars.NewMemoryStore("nonify/development"), avatars.CloudinaryURLs{CloudName: "cloud"}, "nonify/development")
	report, err := service.Reconcile(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if report.LegacyOrForeign == 0 {
		t.Fatal("debe detectar referencias legadas")
	}
	if len(report.LegacySamples) == 0 {
		t.Fatal("debe informar muestras de referencias legadas")
	}
}
