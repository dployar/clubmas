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
		Schemas:       schemas,
	})
}

// baseURL devuelve la raíz absoluta de la petición sin barra final.
func baseURL(r *web.Request) string {
	return site.BaseURL(r.Root())
}
