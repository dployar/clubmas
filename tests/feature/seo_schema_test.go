package feature_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"app/tests"
)

var jsonLDBlock = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

func TestHomeStructuredDataIsValidAndEntityConsistent(t *testing.T) {
	client := tests.New(t)
	body := client.Get("/").AssertOK().Body

	schemas := decodeJSONLD(t, body)
	types := map[string]bool{}
	for _, schema := range schemas {
		kind, _ := schema["@type"].(string)
		types[kind] = true
	}

	for _, want := range []string{"Organization", "WebSite", "WebPage", "SoftwareApplication"} {
		if !types[want] {
			t.Errorf("falta el schema %s; encontrados: %v", want, types)
		}
	}
	for _, forbidden := range []string{"Offer", "AggregateRating", "Review"} {
		if types[forbidden] {
			t.Errorf("schema no respaldado presente: %s", forbidden)
		}
	}

	for _, schema := range schemas {
		if schema["@type"] != "Organization" {
			continue
		}
		if _, ok := schema["sameAs"]; ok {
			t.Errorf("sameAs no debe declararse sin perfiles verificados: %v", schema["sameAs"])
		}
	}
}

func TestFAQStructuredDataMatchesVisibleQuestions(t *testing.T) {
	client := tests.New(t)
	body := client.Get("/preguntas-frecuentes").AssertOK().Body

	schemas := decodeJSONLD(t, body)
	var faq map[string]any
	for _, schema := range schemas {
		if schema["@type"] == "FAQPage" {
			faq = schema
		}
	}
	if faq == nil {
		t.Fatal("no se encontró FAQPage en el JSON-LD")
	}

	questions, _ := faq["mainEntity"].([]any)
	if len(questions) == 0 {
		t.Fatal("FAQPage no contiene preguntas")
	}
	for _, raw := range questions {
		question, _ := raw.(map[string]any)
		name, _ := question["name"].(string)
		if name == "" {
			t.Errorf("pregunta vacía en FAQPage: %v", question)
			continue
		}
		client.Get("/preguntas-frecuentes").AssertSee(name)
	}
}

func decodeJSONLD(t *testing.T, body string) []map[string]any {
	t.Helper()

	matches := jsonLDBlock.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		t.Fatal("no se encontraron bloques JSON-LD")
	}

	schemas := make([]map[string]any, 0, len(matches))
	for _, match := range matches {
		var schema map[string]any
		if err := json.Unmarshal([]byte(match[1]), &schema); err != nil {
			t.Errorf("JSON-LD inválido: %v\n%s", err, match[1])
			continue
		}
		schemas = append(schemas, schema)
	}

	return schemas
}
