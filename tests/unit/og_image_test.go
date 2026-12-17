package unit_test

import (
	"image/png"
	"os"
	"testing"
)

func TestSocialImageIs1200x630(t *testing.T) {
	file, err := os.Open("../../public/images/og/nonify-og-1200x630.png")
	if err != nil {
		t.Fatalf("no se pudo abrir la imagen social: %v", err)
	}
	defer file.Close()

	image, err := png.DecodeConfig(file)
	if err != nil {
		t.Fatalf("la imagen social no es un PNG válido: %v", err)
	}
	if image.Width != 1200 || image.Height != 630 {
		t.Errorf("la imagen social mide %dx%d, se esperaba 1200x630", image.Width, image.Height)
	}
}
