package avatars

import "strings"

// URLBuilder genera URLs de entrega optimizadas por tamaño.
type URLBuilder interface {
	URL(publicID string, size Size) string
}

// CloudinaryURLs construye URLs de entrega de Cloudinary con recorte cuadrado,
// detección de rostro para personas y formato/calidad automáticos.
type CloudinaryURLs struct {
	CloudName string
	// BaseURL permite apuntar a otro dominio de entrega; por defecto usa
	// res.cloudinary.com.
	BaseURL string
}

// URL devuelve la URL transformada para el tamaño pedido. Nunca devuelve el
// archivo original sin transformar, salvo que el identificador ya sea una URL
// absoluta (imágenes externas de demostración heredadas).
func (c CloudinaryURLs) URL(publicID string, size Size) string {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return ""
	}
	if strings.HasPrefix(publicID, "https://") || strings.HasPrefix(publicID, "http://") {
		return publicID
	}

	if strings.TrimSpace(c.CloudName) == "" {
		return ""
	}

	base := c.BaseURL
	if base == "" {
		base = "https://res.cloudinary.com"
	}

	dimension := itoa(int64(size.PixelSize()))
	crop := "c_fill,w_" + dimension + ",h_" + dimension
	if strings.Contains(publicID, "/users/") {
		crop = "c_fill,g_face,w_" + dimension + ",h_" + dimension
	}
	transformation := crop + ",f_auto,q_auto,fl_strip_profile"

	return strings.TrimSuffix(base, "/") + "/" + c.CloudName + "/image/upload/" + transformation + "/" + publicID
}
