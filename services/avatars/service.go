package avatars

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"app/services/tenancy"
)

// Acting describe al usuario que realiza el cambio, para la auditoría.
type Acting struct {
	UserID *int64
	IP     string
}

// ErrConflict indica que el avatar cambió por otra operación concurrente.
var ErrConflict = errors.New("el avatar cambió durante la operación")

// ErrMediaNotFound indica que el avatar no existe o no pertenece al entorno.
var ErrMediaNotFound = errors.New("avatar no encontrado")

// ErrMediaUnavailable indica que no se pudo obtener la imagen del proveedor.
var ErrMediaUnavailable = errors.New("avatar no disponible")

// Service orquesta validación, subida, persistencia, limpieza y auditoría.
type Service struct {
	store      Store
	urls       URLBuilder
	rootFolder string
}

// NewService construye el servicio con su proveedor de imágenes.
func NewService(store Store, urls URLBuilder, roots ...string) *Service {
	root := DefaultRootFolder
	if len(roots) > 0 && strings.TrimSpace(roots[0]) != "" {
		root = strings.Trim(strings.TrimSpace(roots[0]), "/")
	}
	return &Service{store: store, urls: urls, rootFolder: root}
}

// RootFolder devuelve la raíz lógica configurada para este servicio.
func (s *Service) RootFolder() string { return s.rootFolder }

// Set valida/sube la imagen nueva, persiste su identificador y borra la anterior
// solo si pertenece al entorno configurado. Si la subida o la persistencia
// fallan, la entidad conserva su avatar previo y se limpia la imagen nueva.
func (s *Service) Set(ctx context.Context, actor Acting, target Target, previous string, file File, save func(publicID string) error) error {
	prepared, err := prepareImage(file)
	if err != nil {
		return err
	}

	target.RootFolder = s.rootFolder
	publicID, err := s.store.Upload(ctx, target, prepared)
	if err != nil {
		return err
	}

	if err := save(publicID); err != nil {
		// Evita dejar una imagen huérfana si la persistencia falla.
		s.cleanup(ctx, publicID)
		return err
	}

	if previous != "" && previous != publicID {
		s.cleanup(ctx, previous)
	}

	s.audit(ctx, actor, "avatar.updated", target, true)

	return nil
}

// Clear limpia la referencia de la entidad y elimina la imagen del entorno.
func (s *Service) Clear(ctx context.Context, actor Acting, target Target, publicID string, save func(publicID string) error) error {
	if err := save(""); err != nil {
		return err
	}
	if publicID != "" {
		s.cleanup(ctx, publicID)
	}

	s.audit(ctx, actor, "avatar.removed", target, false)

	return nil
}

// cleanup elimina un recurso del entorno actual. Los recursos legados o de
// otro entorno se preservan sin llamar al proveedor. Si la eliminación falla,
// se conserva una tarea persistente de reintento.
func (s *Service) cleanup(ctx context.Context, publicID string) {
	if !s.belongsToEnvironment(publicID) {
		return
	}
	if err := s.store.Delete(ctx, publicID); err != nil {
		s.recordCleanupTask(ctx, publicID, err)
	}
}

func (s *Service) belongsToEnvironment(publicID string) bool {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" || strings.Contains(publicID, "..") {
		return false
	}
	return strings.HasPrefix(publicID, s.rootFolder+"/")
}

// Build arma el value object que se envía al frontend. Los avatares
// personales nuevos (usuarios y organizaciones dentro del entorno) se sirven
// por la ruta autenticada de la aplicación; los logotipos públicos de comercios
// y las referencias legadas (`clubmas/...` o URLs absolutas) conservan su URL
// pública compatible.
func (s *Service) Build(target Target, publicID string) Avatar {
	avatar := Avatar{
		URLs:     map[Size]string{},
		Initials: Initials(target.Name),
		HasImage: publicID != "",
	}

	if publicID == "" {
		return avatar
	}

	if s.privateDelivery(target.Kind, publicID) {
		base := "/media/avatars/" + string(target.Kind) + "/" + itoa(target.ID)
		for _, size := range []Size{SizeSmall, SizeMedium, SizeLarge} {
			avatar.URLs[size] = base + "/" + string(size)
		}
		return avatar
	}

	for _, size := range []Size{SizeSmall, SizeMedium, SizeLarge} {
		avatar.URLs[size] = s.urls.URL(publicID, size)
	}

	return avatar
}

func (s *Service) privateDelivery(kind Kind, publicID string) bool {
	if kind == KindMerchant {
		return false
	}
	if strings.HasPrefix(publicID, "http://") || strings.HasPrefix(publicID, "https://") {
		return false
	}
	if !s.belongsToEnvironment(publicID) {
		return false
	}
	return strings.Contains(publicID, "/users/avatars/") || strings.Contains(publicID, "/organizations/avatars/")
}

// FetchAvatar obtiene los bytes transformados de un avatar privado desde el
// almacén en memoria (desarrollo/pruebas) o desde Cloudinary usando una URL
// firmada de tipo authenticated. Para recursos de la versión anterior que
// quedaron como upload público dentro del entorno, admite un fallback de solo
// lectura por URL pública si el recurso authenticated no existe.
func (s *Service) FetchAvatar(ctx context.Context, publicID string, size Size) ([]byte, string, error) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" || strings.Contains(publicID, "..") || !s.belongsToEnvironment(publicID) {
		return nil, "", ErrMediaNotFound
	}
	if !strings.Contains(publicID, "/users/avatars/") && !strings.Contains(publicID, "/organizations/avatars/") {
		return nil, "", ErrMediaNotFound
	}

	if source, ok := s.store.(interface {
		Asset(string) ([]byte, bool)
	}); ok {
		data, found := source.Asset(publicID)
		if !found {
			return nil, "", ErrMediaNotFound
		}
		return data, detectImageType(data), nil
	}

	signed := ""
	if builder, ok := s.urls.(SignedURLBuilder); ok {
		signed = builder.SignedURL(publicID, size)
	}
	if signed == "" {
		return nil, "", ErrMediaUnavailable
	}

	data, contentType, status, err := fetchMedia(ctx, signed)
	if err == nil && status == http.StatusOK && len(data) > 0 {
		return data, contentType, nil
	}

	if err == nil && status == http.StatusNotFound {
		if fallback := s.fallbackPublicURL(publicID, size); fallback != "" && fallback != signed {
			if legacyData, legacyType, legacyStatus, legacyErr := fetchMedia(ctx, fallback); legacyErr == nil && legacyStatus == http.StatusOK && len(legacyData) > 0 {
				return legacyData, legacyType, nil
			}
		}
	}

	if err != nil {
		return nil, "", errors.Join(ErrMediaUnavailable, err)
	}
	return nil, "", ErrMediaUnavailable
}

func (s *Service) fallbackPublicURL(publicID string, size Size) string {
	if strings.HasPrefix(publicID, "http://") || strings.HasPrefix(publicID, "https://") {
		return ""
	}
	return s.urls.URL(publicID, size)
}

const maxMediaBytes = 5 * 1024 * 1024

var mediaHTTPClient = &http.Client{Timeout: 10 * time.Second}

func fetchMedia(ctx context.Context, origin string) ([]byte, string, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, origin, nil)
	if err != nil {
		return nil, "", 0, err
	}
	request.Header.Set("Accept", "image/png,image/jpeg,image/webp;q=0.9,*/*;q=0.1")
	response, err := mediaHTTPClient.Do(request)
	if err != nil {
		return nil, "", 0, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return nil, "", response.StatusCode, nil
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxMediaBytes+1))
	if err != nil {
		return nil, "", response.StatusCode, err
	}
	if len(data) == 0 || len(data) > maxMediaBytes {
		return nil, "", http.StatusBadGateway, ErrMediaUnavailable
	}
	contentType := detectImageType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, "", http.StatusBadGateway, ErrMediaUnavailable
	}
	return data, contentType, response.StatusCode, nil
}

func detectImageType(data []byte) string {
	contentType := http.DetectContentType(data)
	if strings.HasPrefix(contentType, "image/") {
		return contentType
	}
	return "application/octet-stream"
}

// audit registra el cambio sin datos personales ni secretos.
func (s *Service) audit(ctx context.Context, actor Acting, action string, target Target, hasImage bool) {
	details := map[string]any{
		"kind":       string(target.Kind),
		"has_image":  hasImage,
		"changed_at": time.Now().UTC().Format(time.RFC3339),
	}

	_ = tenancy.Write(ctx, actor.UserID, action, string(target.Kind), target.ID, details, actor.IP)
}

// ActingFor describe al usuario autenticado que realiza el cambio.
func ActingFor(userID int64, ip string) Acting {
	id := userID
	return Acting{UserID: &id, IP: ip}
}

// PublicIDOf normaliza un identificador público opcional.
func PublicIDOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// IsInputError indica que la falla proviene del archivo, conflicto o proveedor.
func IsInputError(err error) bool {
	return errors.Is(err, ErrUploadFailed) ||
		errors.Is(err, ErrFileRequired) ||
		errors.Is(err, ErrInvalidImage) ||
		errors.Is(err, ErrImageTooLarge) ||
		errors.Is(err, ErrImageDimensions) ||
		errors.Is(err, ErrConflict)
}
