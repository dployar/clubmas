package public

import (
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/services/site"
)

// applyHead aplica los metadatos registrados y las entidades digitales de una
// ruta pública.
func applyHead(r *web.Request, path string, settings site.Landing) {
	meta, ok := site.Page(path)
	if !ok {
		return
	}

	schemas := []head.Schema{
		site.OrganizationSchema(settings.SameAs()),
		site.WebPageSchema(meta.Title, meta.Description, baseURL(r)+meta.Path),
	}

	head.Merge(r, head.Head{
		Title:         meta.Title,
		TitleTemplate: meta.TitleTemplate,
		Description:   meta.Description,
		Type:          meta.Type,
		Robots:        meta.Robots,
		Canonical:     head.CanonicalURL(site.OfficialURL + meta.Path),
		Schemas:       schemas,
	})
}

// baseURL devuelve el dominio oficial, sin confiar en el Host de la petición.
func baseURL(*web.Request) string {
	return site.OfficialURL
}
