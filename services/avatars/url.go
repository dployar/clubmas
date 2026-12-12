package avatars

import "strings"

// URLBuilder genera URLs de entrega optimizadas por tamaño.
type URLBuilder interface {
	URL(publicID string, size Size) string
}

// CloudinaryURLs construye URLs de entrega de Cloudinary con recorte cuadrado,
// detección de rostro y formato/calidad automáticos.
type CloudinaryURLs struct {
	CloudName string
	// BaseURL permite apuntar a otro dominio de entrega; por defecto usa
	// res.cloudinary.com.
	BaseURL string
}

// URL devuelve la URL transformada para el tamaño pedido. Nunca devuelve el
// archivo original sin transformar.
func (c CloudinaryURLs) URL(publicID string, size Size) string {
	if strings.TrimSpace(publicID) == "" {
		return ""
	}

	base := c.BaseURL
	if base == "" {
		base = "https://res.cloudinary.com"
	}

	dimension := itoa(int64(size.PixelSize()))
	transformation := "c_fill,g_face,w_" + dimension + ",h_" + dimension + ",f_auto,q_auto"

	return strings.TrimSuffix(base, "/") + "/" + c.CloudName + "/image/upload/" + transformation + "/" + publicID
}
