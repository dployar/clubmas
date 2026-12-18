package unit_test

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"

	"io"

	"app/services/avatars"
	"app/tests"
)

type privacyBytesFile struct {
	name string
	data []byte
}

func (f privacyBytesFile) Name() string { return f.name }
func (f privacyBytesFile) Open() (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(f.data)), nil
}

func webpWithGpsMetadata(t *testing.T) []byte {
	t.Helper()
	encoded := "UklGRrQAAABXRUJQVlA4WAoAAAAIAAAABwAABwAAVlA4ICYAAABQAQCdASoIAAgAAUAmJaAABdUAAP7xTS//+fmf/4Yf/+GH9EgAAEVYSUZoAAAATU0AKgAAAAgAAgEOAAIAAAALAAAAJoglAAQAAAABAAAAMgAAAABHUFMtc2VjcmV0AAAAAgABAAIAAAACTgAAAAACAAUAAAADAAAAUAAAAAAAAAAZAAAAAQAAABEAAAABAAAAAAAAAAE="
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("GPS-secret")) {
		t.Fatal("el fixture WebP debe contener metadatos")
	}
	return data
}

func TestSignedCloudinaryURLUsesAuthenticatedDelivery(t *testing.T) {
	builder := avatars.CloudinaryURLs{CloudName: "cloud", APIKey: "key", APISecret: "secret"}
	signed := builder.SignedURL("nonify/production/users/avatars/abc", avatars.SizeMedium)
	for _, want := range []string{
		"https://res.cloudinary.com/cloud/image/authenticated/s--",
		"c_fill,g_face,w_96,h_96,f_auto,q_auto,fl_strip_profile",
		"nonify/production/users/avatars/abc",
	} {
		if !strings.Contains(signed, want) {
			t.Fatalf("URL firmada %q no contiene %q", signed, want)
		}
	}
	if strings.Contains(signed, "secret") || strings.Contains(signed, "/image/upload/") {
		t.Fatalf("la URL firmada no debe exponer secreto ni usar upload público: %q", signed)
	}
	if builderWithoutSecret := (avatars.CloudinaryURLs{CloudName: "cloud"}); builderWithoutSecret.SignedURL("nonify/production/users/avatars/abc", avatars.SizeMedium) != "" {
		t.Fatal("sin credenciales no debe emitirse URL firmada")
	}
}

func TestServiceBuildUsesAuthenticatedRouteForPersonalAvatarsOnly(t *testing.T) {
	service := avatars.NewService(
		avatars.NewMemoryStore("nonify/production"),
		avatars.CloudinaryURLs{CloudName: "cloud", APIKey: "key", APISecret: "secret"},
		"nonify/production",
	)

	user := service.Build(avatars.Target{Kind: avatars.KindUser, ID: 7, Name: "Ana"}, "nonify/production/users/avatars/abc")
	if got := user.URLs[avatars.SizeMedium]; got != "/media/avatars/user/7/md" {
		t.Fatalf("URL de usuario = %q", got)
	}
	org := service.Build(avatars.Target{Kind: avatars.KindOrganization, ID: 12, Name: "Empresa"}, "nonify/production/organizations/avatars/def")
	if got := org.URLs[avatars.SizeLarge]; got != "/media/avatars/organization/12/lg" {
		t.Fatalf("URL de organización = %q", got)
	}
	merchant := service.Build(avatars.Target{Kind: avatars.KindMerchant, ID: 3, Name: "Café"}, "nonify/production/merchants/avatars/ghi")
	if got := merchant.URLs[avatars.SizeSmall]; !strings.Contains(got, "res.cloudinary.com/cloud/image/upload/") || !strings.Contains(got, "/merchants/avatars/ghi") {
		t.Fatalf("el logotipo de comercio debe seguir siendo público: %q", got)
	}
	legacy := service.Build(avatars.Target{Kind: avatars.KindUser, ID: 7, Name: "Ana"}, "clubmas/users/7/legado")
	if got := legacy.URLs[avatars.SizeSmall]; !strings.Contains(got, "res.cloudinary.com/cloud/image/upload/") || !strings.Contains(got, "clubmas/users/7/legado") {
		t.Fatalf("el avatar legado debe seguir sirviéndose: %q", got)
	}
}

func TestWebPIsConvertedToPNGAndStripsMetadata(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore("nonify/development")
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "cloud"}, "nonify/development")
	target := avatars.Target{Kind: avatars.KindUser, ID: 1, Name: "Ana"}
	var saved string
	if err := service.Set(client.Context(), avatars.Acting{}, target, "", privacyBytesFile{"foto.webp", webpWithGpsMetadata(t)}, func(publicID string) error {
		saved = publicID
		return nil
	}); err != nil {
		t.Fatalf("WebP válido rechazado: %v", err)
	}
	uploaded := store.LastUpload()
	if saved == "" || !bytes.HasPrefix(uploaded, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("la subida WebP debe convertirse a PNG: % x", uploaded[:min(8, len(uploaded))])
	}
	if bytes.Contains(uploaded, []byte("RIFF")) || bytes.Contains(uploaded, []byte("GPS-secret")) {
		t.Fatal("el PNG recodificado no debe conservar el contenedor ni metadatos del WebP")
	}
	if _, err := png.Decode(bytes.NewReader(uploaded)); err != nil {
		t.Fatalf("el PNG resultante debe ser válido: %v", err)
	}
}
