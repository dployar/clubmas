package unit_test

import (
	"testing"

	"app/services/site"
)

func findPage(pages []site.PageAvailability, path string) site.PageAvailability {
	for _, page := range pages {
		if page.Meta.Path == path {
			return page
		}
	}
	return site.PageAvailability{}
}

func TestResolvePagesDefaultOnlyPublicStaticPagesAvailable(t *testing.T) {
	pages := site.ResolvePages(site.Landing{}, map[string]bool{})

	for _, path := range []string{"/", "/preguntas-frecuentes"} {
		page := findPage(pages, path)
		if !page.Available || !page.Linkable || !page.Indexable {
			t.Errorf("%s debe estar disponible, enlazable e indexable por defecto: %+v", path, page)
		}
	}
	for _, path := range []string{"/empresas", "/comercios", "/colaboradores", "/privacidad", "/terminos", "/recursos"} {
		page := findPage(pages, path)
		if page.Available || page.Linkable || page.Indexable {
			t.Errorf("%s no debe estar disponible por defecto: %+v", path, page)
		}
	}
}

func TestResolvePagesLegalRequiresFileApprovalAndPublication(t *testing.T) {
	cases := []struct {
		name      string
		published []string
		approved  map[string]bool
		want      bool
	}{
		{"sin publicar ni aprobar", nil, map[string]bool{}, false},
		{"publicado sin aprobar", []string{"privacy"}, map[string]bool{}, false},
		{"aprobado sin publicar", nil, map[string]bool{"privacidad": true}, false},
		{"publicado y aprobado", []string{"privacy"}, map[string]bool{"privacidad": true}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pages := site.ResolvePages(site.Landing{PublishedPages: tc.published}, tc.approved)
			page := findPage(pages, "/privacidad")
			if page.Available != tc.want || page.Linkable != tc.want || page.Indexable != tc.want {
				t.Errorf("esperado %v, obtenido %+v", tc.want, page)
			}
		})
	}
}

func TestResolvePagesPricingEditorialException(t *testing.T) {
	// Sin aprobar ni publicar: responde 200, se enlaza, no se indexa.
	page := findPage(site.ResolvePages(site.Landing{}, map[string]bool{}), "/precios")
	if !page.Available || !page.Linkable || page.Indexable {
		t.Errorf("precios sin aprobar: %+v", page)
	}

	// Publicado pero sin aprobar: sigue sin indexarse.
	page = findPage(site.ResolvePages(site.Landing{PublishedPages: []string{"pricing"}}, map[string]bool{}), "/precios")
	if !page.Available || page.Indexable {
		t.Errorf("precios publicado sin aprobar: %+v", page)
	}

}

func TestResolvePagesCommercialAndResourcesFollowPublication(t *testing.T) {
	pages := site.ResolvePages(site.Landing{PublishedPages: []string{"commercial", "resources"}}, map[string]bool{})
	for _, path := range []string{"/empresas", "/comercios", "/colaboradores", "/recursos"} {
		page := findPage(pages, path)
		if !page.Available || !page.Linkable || !page.Indexable {
			t.Errorf("%s debe estar disponible al publicarse commercial/resources: %+v", path, page)
		}
	}
}

func TestSitemapPagesExcludesUnapprovedPricing(t *testing.T) {
	settings := site.Landing{PublishedPages: []string{"pricing", "commercial"}}
	entries, err := site.SitemapPages(settings)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, entry := range entries {
		paths[entry.Path] = true
	}
	if paths["/precios"] {
		t.Error("/precios no debe estar en el sitemap sin aprobación editorial")
	}
	if !paths["/empresas"] {
		t.Error("/empresas debe estar en el sitemap al publicarse")
	}
}
