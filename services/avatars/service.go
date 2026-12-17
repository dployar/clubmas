package avatars

import (
	"context"
	"errors"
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

// Build arma el value object que se envía al frontend.
func (s *Service) Build(target Target, publicID string) Avatar {
	avatar := Avatar{
		PublicID: publicID,
		URLs:     map[Size]string{},
		Initials: Initials(target.Name),
		HasImage: publicID != "",
	}

	if publicID == "" {
		return avatar
	}

	for _, size := range []Size{SizeSmall, SizeMedium, SizeLarge} {
		avatar.URLs[size] = s.urls.URL(publicID, size)
	}

	return avatar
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
