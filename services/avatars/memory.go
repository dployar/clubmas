package avatars

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
)

// MemoryStore guarda las imágenes en memoria. Se usa en pruebas y en entornos
// de desarrollo sin credenciales; nunca en producción.
type MemoryStore struct {
	mu      sync.Mutex
	root    string
	assets  map[string][]byte
	deleted []string
	last    []byte
	// FailUpload fuerza un error de subida, para simular fallas del proveedor.
	FailUpload bool
	// FailDelete fuerza un error de borrado.
	FailDelete bool
}

// NewMemoryStore crea un almacén en memoria vacío.
func NewMemoryStore(roots ...string) *MemoryStore {
	root := DefaultRootFolder
	if len(roots) > 0 && strings.TrimSpace(roots[0]) != "" {
		root = strings.Trim(strings.TrimSpace(roots[0]), "/")
	}
	return &MemoryStore{root: root, assets: map[string][]byte{}}
}

// Upload registra la imagen y devuelve un identificador opaco único.
func (m *MemoryStore) Upload(_ context.Context, target Target, file File) (string, error) {
	if file == nil {
		return "", ErrFileRequired
	}
	if m.FailUpload {
		return "", ErrUploadFailed
	}

	target.RootFolder = m.root
	opened, err := file.Open()
	if err != nil {
		return "", err
	}
	defer opened.Close()
	data, err := io.ReadAll(io.LimitReader(opened, MaxUploadBytes+1))
	if err != nil {
		return "", err
	}

	opaqueID, err := randomPublicID()
	if err != nil {
		return "", err
	}
	publicID := target.Folder() + "/" + opaqueID

	m.mu.Lock()
	defer m.mu.Unlock()
	m.assets[publicID] = append([]byte(nil), data...)
	m.last = data

	return publicID, nil
}

// Delete quita la imagen del almacén y registra el identificador borrado.
func (m *MemoryStore) Delete(_ context.Context, publicID string) error {
	if publicID == "" {
		return nil
	}
	if strings.Contains(publicID, "..") || !strings.HasPrefix(publicID, m.root+"/") {
		return ErrOutsideEnvironment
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

// Asset devuelve los bytes almacenados para la entrega autenticada en pruebas
// y desarrollo sin credenciales (nunca se usa en producción).
func (m *MemoryStore) Asset(publicID string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.assets[publicID]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), data...), true
}

// Deleted devuelve los identificadores borrados, en orden.
func (m *MemoryStore) Deleted() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]string(nil), m.deleted...)
}

// LastUpload devuelve una copia del último contenido recibido (útil en pruebas).
func (m *MemoryStore) LastUpload() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]byte(nil), m.last...)
}
