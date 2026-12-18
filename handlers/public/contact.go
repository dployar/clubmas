package public

import (
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/services/site"
)

// ContactReason es un motivo de contacto y el canal que le corresponde.
type ContactReason struct {
	Value       string
	Label       string
	Email       string
	Description string
}

var contactReasons = []ContactReason{
	{Value: "comercial", Label: "Solicitar información comercial", Email: "hola@nonify.app", Description: "Planes, alcance y condiciones para tu organización o comercio."},
	{Value: "demo", Label: "Solicitar una demostración", Email: "hola@nonify.app", Description: "Coordinamos una presentación de la plataforma."},
	{Value: "empresa", Label: "Incorporar una empresa u organización", Email: "hola@nonify.app", Description: "Alta de una organización, sus programas y beneficiarios."},
	{Value: "comercio", Label: "Incorporar un comercio", Email: "hola@nonify.app", Description: "Sumá tu comercio o tus sucursales a la red de Nonify."},
	{Value: "beneficios", Label: "Consultar sobre beneficios", Email: "beneficios@nonify.app", Description: "Consulta sobre beneficios, cupones o canjes."},
	{Value: "soporte", Label: "Soporte", Email: "hola@nonify.app", Description: "Ayuda con el acceso o el uso de la plataforma."},
	{Value: "privacidad", Label: "Privacidad y datos personales", Email: "hola@nonify.app", Description: "Consultas sobre tratamiento, acceso o eliminación de datos."},
	{Value: "otros", Label: "Otras consultas", Email: "hola@nonify.app", Description: "Cualquier otro tema que quieras comentarnos."},
}

// Contact renderiza la página de contacto y resuelve el canal por motivo.
func Contact(r *web.Request) *web.Response {
	selected := contactReasons[0]
	if value := r.URL.Query().Get("motivo"); value != "" {
		for _, reason := range contactReasons {
			if reason.Value == value {
				selected = reason
				break
			}
		}
	}

	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{
		Title:       "Contacto",
		Canonical:   head.CanonicalURL(site.OfficialURL + "/contacto"),
		Description: "Canales de contacto de Nonify para empresas, comercios y beneficiarios.",
		Robots:      "noindex, follow",
		Type:        "website",
	})

	return web.View("public.contacto", struct {
		PlatformURL string
		Settings    site.Landing
		Reasons     []ContactReason
		Selected    ContactReason
	}{
		platformBase(r),
		settings,
		contactReasons,
		selected,
	})
}
