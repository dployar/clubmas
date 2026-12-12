package unit_test

import (
	"testing"

	"app/services/avatars"
	"app/tests"
)

func TestAvatarServiceDeletesPreviousImageOnReplace(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore()
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "clubmas"})
	target := avatars.Target{Kind: avatars.KindMerchant, ID: 8, Name: "Café Central"}

	previous, err := store.Upload(client.Context(), target, pngFile(t))
	if err != nil {
		t.Fatal(err)
	}

	var saved string
	if err := service.Set(client.Context(), avatars.Acting{}, target, previous, pngFile(t), func(publicID string) error {
		saved = publicID
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if saved == "" || saved == previous {
		t.Fatalf("se esperaba un identificador nuevo, se obtuvo %q", saved)
	}

	deleted := store.Deleted()
	found := false
	for _, publicID := range deleted {
		if publicID == previous {
			found = true
		}
	}
	if !found {
		t.Fatalf("la imagen anterior debería borrarse; borrados = %v", deleted)
	}
}

func TestAvatarServiceClearsReferenceEvenWhenProviderDeleteFails(t *testing.T) {
	client := tests.New(t)
	store := avatars.NewMemoryStore()
	store.FailDelete = true
	service := avatars.NewService(store, avatars.CloudinaryURLs{CloudName: "clubmas"})
	target := avatars.Target{Kind: avatars.KindUser, ID: 3, Name: "Ana"}

	saved := "sin-imagen"
	if err := service.Clear(client.Context(), avatars.Acting{}, target, "clubmas/users/3/viejo", func(publicID string) error {
		saved = publicID
		return nil
	}); err != nil {
		t.Fatalf("un fallo de borrado no debe romper la baja: %v", err)
	}

	if saved != "" {
		t.Fatalf("la referencia debe quedar vacía, se obtuvo %q", saved)
	}
}
