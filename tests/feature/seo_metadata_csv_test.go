package feature_test

import (
	"encoding/csv"
	"os"
	"strconv"
	"testing"

	"app/services/site"
	"app/tests"
)

// TestApprovedMetadataCSVMatchesCode verifica que el CSV aprobado, el registro
// de metadatos y las longitudes declaradas sean la misma fuente.
func TestApprovedMetadataCSVMatchesCode(t *testing.T) {
	file, err := os.Open("../../04-titles-and-descriptions.csv")
	if err != nil {
		t.Fatalf("no se pudo abrir el CSV de metadatos: %v", err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("CSV inválido: %v", err)
	}
	if len(rows) < 2 {
		t.Fatal("el CSV no tiene filas de datos")
	}

	index := map[string][]string{}
	for _, row := range rows[1:] {
		if len(row) != 7 {
			t.Fatalf("fila con %d columnas, se esperaban 7: %v", len(row), row)
		}
		index[row[0]] = row
	}

	pages := site.PublicPages()
	if len(index) != len(pages) {
		t.Errorf("el CSV tiene %d rutas y el código %d", len(index), len(pages))
	}

	for _, page := range pages {
		row, ok := index[page.Path]
		if !ok {
			t.Errorf("falta %s en el CSV", page.Path)
			continue
		}
		if row[1] != page.Title {
			t.Errorf("%s title CSV=%q código=%q", page.Path, row[1], page.Title)
		}
		if row[2] != page.Description {
			t.Errorf("%s description CSV=%q código=%q", page.Path, row[2], page.Description)
		}
		if row[3] != strconv.Itoa(len([]rune(page.Title))) {
			t.Errorf("%s title_length CSV=%s real=%d", page.Path, row[3], len([]rune(page.Title)))
		}
		if row[4] != strconv.Itoa(len([]rune(page.Description))) {
			t.Errorf("%s description_length CSV=%s real=%d", page.Path, row[4], len([]rune(page.Description)))
		}
		canonical := "https://nonify.app" + page.Path
		if page.Path == "/" {
			canonical = "https://nonify.app/"
		}
		if row[5] != canonical {
			t.Errorf("%s canonical CSV=%q esperado=%q", page.Path, row[5], canonical)
		}
		if (row[6] == "true") != page.Approved {
			t.Errorf("%s: approved CSV=%s código=%v", page.Path, row[6], page.Approved)
		}
	}

	previouslyApproved := []string{
		"/", "/empresas", "/comercios", "/colaboradores",
		"/preguntas-frecuentes", "/privacidad", "/terminos", "/recursos",
	}
	for _, path := range previouslyApproved {
		meta, ok := site.Page(path)
		if !ok || !meta.Approved {
			t.Errorf("%s debe seguir aprobada", path)
		}
	}
	if meta, ok := site.Page("/precios"); !ok || meta.Approved {
		t.Errorf("/precios debe existir y permanecer pendiente de aprobación")
	}
}

// TestApprovedMetadataRendersInHTML comprueba que el HTML servido coincide con
// el registro aprobado en las páginas publicables.
func TestApprovedMetadataRendersInHTML(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial", "resources"},
	}); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		"/",
		"/preguntas-frecuentes",
		"/empresas",
		"/comercios",
		"/colaboradores",
		"/precios",
		"/recursos",
	} {
		meta, ok := site.Page(path)
		if !ok {
			t.Fatalf("ruta sin metadatos: %s", path)
		}
		client.Get(path).
			AssertOK().
			AssertSee(meta.Title).
			AssertSee(meta.Description).
			AssertSee(`rel="canonical"`)
	}
}
