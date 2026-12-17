package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"app/services/site"
	"app/tests"
)

var (
	htmlTags  = regexp.MustCompile(`<[^>]+>`)
	wordToken = regexp.MustCompile(`[\p{L}\p{N}]+`)
)

func countWords(body string) int {
	text := htmlTags.ReplaceAllString(body, " ")
	return len(wordToken.FindAllString(text, -1))
}

func TestCommercialPagesHaveUniqueContentMetadataAndCTAs(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial"},
	}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		path  string
		title string
		h1    string
		cta   string
	}{
		{"/empresas", "Nonify para empresas: beneficios corporativos", "Beneficios que tu equipo realmente usa", "Solicitar una demo"},
		{"/comercios", "Nonify para comercios: sumá beneficios", "Llegá a comunidades de colaboradores y fidelizá clientes", "Solicitar afiliación"},
		{"/colaboradores", "Nonify para colaboradores: tus beneficios", "Tus beneficios, en un solo lugar", "Conocer Nonify para empresas"},
	}

	seenTitles := map[string]bool{}
	seenBody := map[string]bool{}
	for _, tc := range cases {
		meta, ok := site.Page(tc.path)
		if !ok {
			t.Fatalf("sin metadatos para %s", tc.path)
		}
		if meta.Title != tc.title {
			t.Errorf("%s title = %q, se esperaba %q", tc.path, meta.Title, tc.title)
		}
		if seenTitles[meta.Title] {
			t.Errorf("title duplicado en %s", tc.path)
		}
		seenTitles[meta.Title] = true

		body := client.Get(tc.path).
			AssertOK().
			AssertSee(meta.Title).
			AssertSee(meta.Description).
			AssertSee(tc.cta).
			AssertSee(`href="/empresas"`).
			AssertSee(`href="/comercios"`).
			AssertSee(`href="/colaboradores"`).
			Body

		if got := strings.Count(body, "<h1"); got != 1 {
			t.Errorf("%s tiene %d H1", tc.path, got)
		}
		if !strings.Contains(body, tc.h1) {
			t.Errorf("%s no contiene el H1 esperado %q", tc.path, tc.h1)
		}
		if words := countWords(body); words < 600 {
			t.Errorf("%s tiene %d palabras, se requieren ≥600", tc.path, words)
		}
		if seenBody[body] {
			t.Errorf("contenido duplicado en %s", tc.path)
		}
		seenBody[body] = true
	}
}
