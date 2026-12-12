package avatars

import (
	"context"
	"errors"
	"sync"

	"go.laravel.com/str"
)

// MemoryStore guarda las imágenes en memoria. Se usa en pruebas y en entornos
// sin credenciales de Cloudinary; no persiste entre procesos.
type MemoryStore struct {
	mu      sync.Mutex
	assets  map[string]struct{}
	deleted []string
	// FailUpload fuerza un error de subida, para simular fallas del proveedor.
	FailUpload bool
	// FailDelete fuerza un error de borrado.
	FailDelete bool
}

// NewMemoryStore crea un almacén en memoria vacío.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{assets: map[string]struct{}{}}
}

// Upload registra la imagen y devuelve un identificador determinístico.
func (m *MemoryStore) Upload(_ context.Context, target Target, file File) (string, error) {
	if file == nil {
		return "", ErrFileRequired
	}
	if m.FailUpload {
		return "", ErrUploadFailed
	}

	publicID := target.Folder() + "/" + str.Random(20)

	m.mu.Lock()
	defer m.mu.Unlock()
	m.assets[publicID] = struct{}{}

	return publicID, nil
}

// Delete quita la imagen del almacén y registra el identificador borrado.
func (m *MemoryStore) Delete(_ context.Context, publicID string) error {
	if publicID == "" {
		return nil
	}
	if m.FailDelete {
		return errors.New("fallo simulado al borrar")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.assets, publicID)
	m.deleted = append(m.deleted, publicID)

	return nil
}

// Has indica si un identificador sigue almacenado.
func (m *MemoryStore) Has(publicID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.assets[publicID]

	return ok
}

// Deleted devuelve los identificadores borrados, en orden.
func (m *MemoryStore) Deleted() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]string(nil), m.deleted...)
}
