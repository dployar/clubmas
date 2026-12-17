package avatars

import (
	"strings"
	"unicode"
)

// Kind identifica la entidad dueña del avatar.
type Kind string

const (
	KindUser         Kind = "user"
	KindOrganization Kind = "organization"
	KindMerchant     Kind = "merchant"
)

// Size es el tamaño de uso de la imagen entregada.
type Size string

const (
	SizeSmall  Size = "sm" // 40 px
	SizeMedium Size = "md" // 96 px
	SizeLarge  Size = "lg" // 256 px
)

// PixelSize devuelve el ancho y alto en píxeles de un tamaño.
func (s Size) PixelSize() int {
	switch s {
	case SizeSmall:
		return 40
	case SizeLarge:
		return 256
	default:
		return 96
	}
}

// DefaultRootFolder es la raíz por defecto para pruebas y desarrollo.
const DefaultRootFolder = "nonify/development"

// Target describe la entidad cuyo avatar se gestiona.
type Target struct {
	Kind Kind
	ID   int64
	// Name es el nombre visible, usado para las iniciales y el texto alternativo.
	Name string
	// RootFolder es la raíz de entorno configurada (nonify/<entorno>).
	RootFolder string
}

// Folder devuelve la carpeta lógica de Cloudinary para avatares de la entidad.
// No incluye datos personales ni identificadores de la entidad.
func (t Target) Folder() string {
	root := strings.Trim(strings.TrimSpace(t.RootFolder), "/")
	if root == "" {
		root = DefaultRootFolder
	}
	return root + "/" + kindFolder(t.Kind) + "/avatars"
}

func kindFolder(kind Kind) string {
	switch kind {
	case KindOrganization:
		return "organizations"
	case KindMerchant:
		return "merchants"
	default:
		return "users"
	}
}

// Avatar es el value object que se envía al frontend.
type Avatar struct {
	PublicID string          `json:"public_id"`
	URLs     map[Size]string `json:"urls"`
	Initials string          `json:"initials"`
	HasImage bool            `json:"has_image"`
}

// Initials deriva una o dos iniciales a partir de un nombre visible.
func Initials(name string) string {
	words := strings.Fields(strings.TrimSpace(name))
	if len(words) == 0 {
		return "?"
	}

	var initials strings.Builder
	for _, word := range words {
		for _, r := range word {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				initials.WriteRune(unicode.ToUpper(r))
				break
			}
		}
		if initials.Len() == 2 {
			break
		}
	}

	if initials.Len() == 0 {
		return "?"
	}

	return initials.String()
}

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}

	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}

	return string(digits)
}

// URLOf devuelve la URL de un tamaño por su nombre (sm, md, lg), para usar en
// plantillas HTML.
func (a Avatar) URLOf(size string) string {
	return a.URLs[Size(size)]
}
