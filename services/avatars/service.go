package avatars

import (
	"context"
	"errors"
	"time"

	"app/services/tenancy"
)

// Acting describe al usuario que realiza el cambio, para la auditoría.
type Acting struct {
	UserID *int64
	IP     string
}

// Service orquesta validación, subida, persistencia, limpieza y auditoría.
type Service struct {
	store Store
	urls  URLBuilder
}

// NewService construye el servicio con su proveedor de imágenes.
func NewService(store Store, urls URLBuilder) *Service {
	return &Service{store: store, urls: urls}
}

// Set sube la imagen nueva, persiste su identificador y borra la anterior.
// Si la subida o la persistencia fallan, la entidad conserva su avatar previo.
func (s *Service) Set(ctx context.Context, actor Acting, target Target, previous string, file File, save func(publicID string) error) error {
	publicID, err := s.store.Upload(ctx, target, file)
	if err != nil {
		return err
	}

	if err := save(publicID); err != nil {
		// Evita dejar una imagen huérfana si la persistencia falla.
		_ = s.store.Delete(ctx, publicID)

		return err
	}

	if previous != "" && previous != publicID {
		// La limpieza es best effort: un fallo no invalida el cambio ya guardado.
		_ = s.store.Delete(ctx, previous)
	}

	s.audit(ctx, actor, "avatar.updated", target, true)

	return nil
}

// Clear limpia la referencia de la entidad y borra la imagen del proveedor.
func (s *Service) Clear(ctx context.Context, actor Acting, target Target, publicID string, save func(publicID string) error) error {
	if err := save(""); err != nil {
		return err
	}

	if publicID != "" {
		// Best effort, igual que en Set.
		_ = s.store.Delete(ctx, publicID)
	}

	s.audit(ctx, actor, "avatar.removed", target, false)

	return nil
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

// audit registra el cambio. Un fallo de auditoría no revierte la operación,
// porque el avatar ya quedó persistido.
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

// IsInputError indica que la falla proviene del archivo o del proveedor y debe
// mostrarse como error de validación.
func IsInputError(err error) bool {
	return errors.Is(err, ErrUploadFailed) || errors.Is(err, ErrFileRequired)
}
