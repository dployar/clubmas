package public

import (
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/services/site"
)

// ResourcesIndex publica el índice de artículos aprobados.
func ResourcesIndex(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}
	status, found, err := site.PageStatus(settings, "/recursos")
	if err != nil {
		return web.Fail(err)
	}
	if !found || !status.Available {
		return web.Abort(404)
	}

	all, err := site.ResourceArticles()
	if err != nil {
		return web.Fail(err)
	}
	articles := make([]site.ResourceArticle, 0, len(all))
	for _, article := range all {
		if article.Approved {
			articles = append(articles, article)
		}
	}

	applyHead(r, "/recursos", settings)

	return web.View("public.resources.index", struct {
		PlatformURL string
		Articles    []site.ResourceArticle
		Settings    site.Landing
	}{platformBase(r), articles, settings})
}

// ResourceShow publica un artículo aprobado.
func ResourceShow(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}
	status, found, err := site.PageStatus(settings, "/recursos")
	if err != nil {
		return web.Fail(err)
	}
	if !found || !status.Available {
		return web.Abort(404)
	}

	article, ok, err := site.ResourceBySlug(r.RouteField("slug"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok || !article.Approved {
		return web.Abort(404)
	}

	head.Merge(r, head.Head{
		Title:       article.Title,
		Description: article.Description,
		Type:        "article",
		Robots:      "index, follow",
		Canonical:   head.CanonicalURL(site.OfficialURL + "/recursos/" + article.Slug),
		Schemas: []head.Schema{
			site.OrganizationSchema(settings.SameAs()),
			site.WebPageSchema(article.Title, article.Description, site.OfficialURL+"/recursos/"+article.Slug),
		},
	})

	return web.View("public.resources.show", struct {
		PlatformURL string
		Article     site.ResourceArticle
		Settings    site.Landing
	}{platformBase(r), article, settings})
}
