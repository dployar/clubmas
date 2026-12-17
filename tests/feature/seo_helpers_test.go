package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

var internalHref = regexp.MustCompile(`href="(/[^"#?]*)"`)

// assertSEOHead exige los metadatos mínimos de una página pública.
func assertSEOHead(t *testing.T, path, body string) {
	t.Helper()

	for _, want := range []string{
		`rel="canonical"`,
		`property="og:title"`,
		`name="twitter:card"`,
		`name="description"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("%s no contiene %s", path, want)
		}
	}
}

// assertSingleH1 exige exactamente un H1 por página.
func assertSingleH1(t *testing.T, path, body string) {
	t.Helper()

	if got := strings.Count(body, "<h1"); got != 1 {
		t.Errorf("%s tiene %d elementos H1, se esperaba exactamente 1", path, got)
	}
}

// assertNoBrokenInternalLinks solicita cada enlace interno una sola vez.
func assertNoBrokenInternalLinks(t *testing.T, client *laraveltest.Client, path, body string, checked map[string]bool) {
	t.Helper()

	for _, link := range internalHref.FindAllStringSubmatch(body, -1) {
		target := link[1]
		if target == "" || checked[target] {
			continue
		}
		checked[target] = true
		if response := client.Get(target); response.Status >= 400 {
			t.Errorf("enlace interno roto %s (desde %s): %d", target, path, response.Status)
		}
	}
}
