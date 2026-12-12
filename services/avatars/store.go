package avatars

import (
	"context"
	"errors"
	"strings"

	cloudinary "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"go.laravel.com/str"
)

// ErrUploadFailed indica que el proveedor externo no pudo guardar la imagen.
var ErrUploadFailed = errors.New("no se pudo guardar la imagen")

// ErrFileRequired indica que la operación necesita una imagen.
var ErrFileRequired = errors.New("archivo requerido")

// Store sube y elimina imágenes en el proveedor externo.
type Store interface {
	Upload(ctx context.Context, target Target, file File) (publicID string, err error)
	Delete(ctx context.Context, publicID string) error
}

// cloudinaryStore implementa Store con el SDK oficial de Cloudinary.
type cloudinaryStore struct {
	client *cloudinary.Cloudinary
}

// NewCloudinaryStore construye un Store a partir de una URL de Cloudinary con
// el formato cloudinary://{api_key}:{api_secret}@{cloud_name}.
func NewCloudinaryStore(cloudinaryURL string) (Store, error) {
	client, err := cloudinary.NewFromURL(strings.TrimSpace(cloudinaryURL))
	if err != nil {
		return nil, err
	}

	return &cloudinaryStore{client: client}, nil
}

// Upload envía la imagen y devuelve su identificador público.
func (s *cloudinaryStore) Upload(ctx context.Context, target Target, file File) (string, error) {
	if file == nil {
		return "", ErrFileRequired
	}

	opened, err := file.Open()
	if err != nil {
		return "", err
	}
	defer opened.Close()

	result, err := s.client.Upload.Upload(ctx, opened, uploader.UploadParams{
		PublicID:       target.Folder() + "/" + str.Random(20),
		Folder:         target.Folder(),
		ResourceType:   "image",
		AllowedFormats: []string{"jpg", "jpeg", "png", "webp"},
		Overwrite:      boolPtr(false),
	})
	if err != nil {
		return "", errors.Join(ErrUploadFailed, err)
	}
	if result == nil || result.PublicID == "" {
		return "", ErrUploadFailed
	}

	return result.PublicID, nil
}

// Delete elimina la imagen del proveedor. Es idempotente: borrar un
// identificador inexistente no es un error.
func (s *cloudinaryStore) Delete(ctx context.Context, publicID string) error {
	if strings.TrimSpace(publicID) == "" {
		return nil
	}

	_, err := s.client.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: "image",
		Invalidate:   boolPtr(true),
	})
	if err != nil {
		return err
	}

	return nil
}

func boolPtr(value bool) *bool {
	return &value
}
