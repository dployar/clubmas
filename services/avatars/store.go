package avatars

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	cloudinary "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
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

// ErrorStore representa un almacén no disponible por configuración inválida.
// Devuelve el error en cada operación en lugar de caer silenciosamente a memoria.
type ErrorStore struct {
	Err error
}

func NewErrorStore(err error) *ErrorStore { return &ErrorStore{Err: err} }

func (s *ErrorStore) Upload(context.Context, Target, File) (string, error) { return "", s.Err }
func (s *ErrorStore) Delete(context.Context, string) error                 { return s.Err }

// cloudinaryStore implementa Store con el SDK oficial de Cloudinary.
type cloudinaryStore struct {
	client     *cloudinary.Cloudinary
	rootFolder string
	folderMode string
}

// NewCloudinaryStore construye un Store legado a partir de una URL
// cloudinary://{api_key}:{api_secret}@{cloud_name}.
func NewCloudinaryStore(cloudinaryURL string) (Store, error) {
	client, err := cloudinary.NewFromURL(strings.TrimSpace(cloudinaryURL))
	if err != nil {
		return nil, err
	}

	return &cloudinaryStore{client: client, rootFolder: DefaultRootFolder, folderMode: "dynamic"}, nil
}

// NewCloudinaryStoreForConfig construye el Store desde la configuración validada.
func NewCloudinaryStoreForConfig(cfg Config) (Store, error) {
	client, err := cloudinary.NewFromParams(cfg.CloudName, cfg.APIKey, cfg.APISecret)
	if err != nil {
		return nil, err
	}

	folderMode := cfg.FolderMode
	if folderMode == "" {
		folderMode = "dynamic"
	}

	return &cloudinaryStore{client: client, rootFolder: cfg.RootFolder, folderMode: folderMode}, nil
}

// Upload envía la imagen al entorno configurado y devuelve su identificador opaco.
func (s *cloudinaryStore) Upload(ctx context.Context, target Target, file File) (string, error) {
	if file == nil {
		return "", ErrFileRequired
	}

	opened, err := file.Open()
	if err != nil {
		return "", err
	}
	defer opened.Close()

	target.RootFolder = s.rootFolder
	folder := target.Folder()
	opaqueID, err := randomPublicID()
	if err != nil {
		return "", err
	}
	fullID := folder + "/" + opaqueID

	params := uploader.UploadParams{
		ResourceType:   "image",
		AllowedFormats: []string{"jpg", "jpeg", "png", "webp"},
		Overwrite:      boolPtr(false),
		Type:           deliveryTypeFor(target.Kind),
	}
	if s.folderMode == "fixed" {
		params.PublicID = fullID
		params.AssetFolder = folder
	} else {
		// En carpetas dinámicas Cloudinary antepone Folder al public_id.
		params.PublicID = opaqueID
		params.Folder = folder
	}

	result, err := s.client.Upload.Upload(ctx, opened, params)
	if err != nil {
		return "", errors.Join(ErrUploadFailed, err)
	}
	if result == nil || result.PublicID == "" {
		return "", ErrUploadFailed
	}

	return result.PublicID, nil
}

// Delete elimina la imagen del proveedor solo si pertenece a este entorno.
// Es idempotente: borrar un identificador inexistente no es un error.
func (s *cloudinaryStore) Delete(ctx context.Context, publicID string) error {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil
	}
	if strings.Contains(publicID, "..") || !strings.HasPrefix(publicID, s.rootFolder+"/") {
		return ErrOutsideEnvironment
	}

	for _, deliveryType := range deleteDeliveryTypes(publicID) {
		result, err := s.client.Upload.Destroy(ctx, uploader.DestroyParams{
			PublicID:     publicID,
			ResourceType: "image",
			Type:         string(deliveryType),
			Invalidate:   boolPtr(true),
		})
		if err != nil {
			return err
		}
		if result == nil {
			return ErrUploadFailed
		}
		if result.Error.Message != "" {
			return errors.New(result.Error.Message)
		}
		if result.Result == "ok" {
			return nil
		}
		if result.Result == "not found" {
			// Compatibilidad con recursos previos a la entrega autenticada:
			// si no existe como authenticated, probar upload público.
			continue
		}
		return errors.New("respuesta de eliminación inesperada: " + result.Result)
	}

	return nil
}

func boolPtr(value bool) *bool { return &value }

// deliveryTypeFor decide el tipo de entrega Cloudinary: los avatares
// personales (usuarios y organizaciones) se almacenan como authenticated y no
// pueden descargarse sin URL firmada; los logotipos de comercios son públicos.
func deliveryTypeFor(kind Kind) api.DeliveryType {
	if kind == KindMerchant {
		return api.Upload
	}
	return api.Authenticated
}

func deleteDeliveryTypes(publicID string) []api.DeliveryType {
	if strings.Contains(publicID, "/users/avatars/") || strings.Contains(publicID, "/organizations/avatars/") {
		return []api.DeliveryType{api.Authenticated, api.Upload}
	}
	return []api.DeliveryType{api.Upload}
}

// randomPublicID genera un identificador opaco criptográficamente aleatorio.
func randomPublicID() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", errors.Join(ErrUploadFailed, err)
	}
	return hex.EncodeToString(buffer), nil
}
