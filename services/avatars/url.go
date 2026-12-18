package avatars

import (
	"strings"

	cloudinary "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
)

// URLBuilder genera URLs de entrega optimizadas por tamaño.
type URLBuilder interface {
	URL(publicID string, size Size) string
}

// SignedURLBuilder genera URLs firmadas para recursos autenticados.
type SignedURLBuilder interface {
	SignedURL(publicID string, size Size) string
}

// CloudinaryURLs construye URLs de entrega de Cloudinary con recorte cuadrado,
// detección de rostro para personas y formato/calidad automáticos.
type CloudinaryURLs struct {
	CloudName string
	// APIKey y APISecret permiten firmar URLs de recursos autenticados. Un
	// builder sin credenciales sigue sirviendo recursos públicos/legados.
	APIKey    string
	APISecret string
	// BaseURL permite apuntar a otro dominio de entrega; por defecto usa
	// res.cloudinary.com.
	BaseURL string
}

func transformationFor(publicID string, size Size) string {
	dimension := itoa(int64(size.PixelSize()))
	crop := "c_fill,w_" + dimension + ",h_" + dimension
	if strings.Contains(publicID, "/users/") {
		crop = "c_fill,g_face,w_" + dimension + ",h_" + dimension
	}
	return crop + ",f_auto,q_auto,fl_strip_profile"
}

// URL devuelve la URL pública transformada para el tamaño pedido. Se usa para
// logotipos públicos de comercios y para recursos legados (`clubmas/...` o
// URLs absolutas); los avatares personales nuevos usan SignedURL a través de
// la ruta autenticada de la aplicación. Nunca devuelve el archivo original sin
// transformar, salvo que el identificador ya sea una URL absoluta.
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

	return strings.TrimSuffix(base, "/") + "/" + c.CloudName + "/image/upload/" + transformationFor(publicID, size) + "/" + publicID
}

// SignedURL devuelve una URL firmada de tipo authenticated para recursos
// privados. Sin credenciales completas devuelve cadena vacía para no generar
// URLs inválidas ni filtrar secretos.
func (c CloudinaryURLs) SignedURL(publicID string, size Size) string {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" || c.CloudName == "" || c.APIKey == "" || c.APISecret == "" {
		return ""
	}
	if strings.HasPrefix(publicID, "http://") || strings.HasPrefix(publicID, "https://") {
		return ""
	}

	cld, err := cloudinary.NewFromParams(c.CloudName, c.APIKey, c.APISecret)
	if err != nil {
		return ""
	}
	cld.Config.URL.SignURL = true
	cld.Config.URL.Analytics = false
	if c.BaseURL != "" {
		u, ok := strings.CutPrefix(strings.TrimSuffix(c.BaseURL, "/"), "https://")
		if ok {
			cld.Config.URL.PrivateCDN = true
			cld.Config.URL.SecureCName = u
		}
	}

	asset, err := cld.Image(publicID)
	if err != nil {
		return ""
	}
	asset.DeliveryType = api.Authenticated
	asset.Transformation = transformationFor(publicID, size)
	signed, err := asset.String()
	if err != nil {
		return ""
	}
	return signed
}
