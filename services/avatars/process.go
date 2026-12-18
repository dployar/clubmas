package avatars

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"

	_ "golang.org/x/image/webp"
)

const (
	// MaxUploadBytes es el límite aprobado de 2 MB por imagen.
	MaxUploadBytes = 2 * 1024 * 1024
	// MaxDimension es el borde máximo aceptado en píxeles.
	MaxDimension = 4096
	// MaxPixels evita imágenes descomprimidas excesivas.
	MaxPixels = 16_000_000
)

var (
	ErrInvalidImage    = errInvalidImage("la imagen debe ser JPEG, PNG o WebP válida")
	ErrImageTooLarge   = errInvalidImage("la imagen supera el límite de 2 MB")
	ErrImageDimensions = errInvalidImage("las dimensiones de la imagen superan el máximo permitido")
)

type errInvalidImage string

func (e errInvalidImage) Error() string { return string(e) }

type processedFile struct {
	name string
	data []byte
}

func (p processedFile) Name() string { return p.name }

func (p processedFile) Open() (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(p.data)), nil
}

// prepareImage valida contenido real, formato, tamaño y dimensiones; elimina
// metadatos innecesarios re-codificando JPEG/PNG/WebP (WebP se convierte a PNG)
// antes de almacenar.
func prepareImage(file File) (File, error) {
	if file == nil {
		return nil, ErrFileRequired
	}

	opened, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()

	data, err := io.ReadAll(io.LimitReader(opened, MaxUploadBytes+1))
	if err != nil {
		return nil, ErrInvalidImage
	}
	if len(data) == 0 || len(data) > MaxUploadBytes {
		if len(data) > MaxUploadBytes {
			return nil, ErrImageTooLarge
		}
		return nil, ErrInvalidImage
	}

	detected := http.DetectContentType(data)
	switch detected {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, ErrInvalidImage
	}

	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidImage
	}
	if config.Width > MaxDimension || config.Height > MaxDimension || int64(config.Width)*int64(config.Height) > MaxPixels {
		return nil, ErrImageDimensions
	}

	name := "avatar"
	switch format {
	case "jpeg":
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrInvalidImage
		}
		var buffer bytes.Buffer
		if err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: 88}); err != nil {
			return nil, ErrInvalidImage
		}
		if buffer.Len() > MaxUploadBytes {
			return nil, ErrImageTooLarge
		}
		return processedFile{name: name + ".jpg", data: buffer.Bytes()}, nil
	case "png":
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrInvalidImage
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, img); err != nil {
			return nil, ErrInvalidImage
		}
		if buffer.Len() > MaxUploadBytes {
			return nil, ErrImageTooLarge
		}
		return processedFile{name: name + ".png", data: buffer.Bytes()}, nil
	case "webp":
		// Se decodifica completo para rechazar archivos corruptos/maliciosos y
		// se recodifica a PNG para eliminar de forma efectiva metadatos/chunks
		// EXIF, XMP, ICC y perfiles del WebP original (x/image/webp no expone
		// codificador). El PNG resultante conserva transparencia y es compatible
		// con la lista blanca de carga y la entrega transformada.
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrInvalidImage
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, img); err != nil {
			return nil, ErrInvalidImage
		}
		if buffer.Len() > MaxUploadBytes {
			return nil, ErrImageTooLarge
		}
		return processedFile{name: name + ".png", data: buffer.Bytes()}, nil
	default:
		return nil, ErrInvalidImage
	}
}
