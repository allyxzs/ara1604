package main

import (
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestTrilingualPage(t *testing.T) {
	for _, s := range []string{`"en":{`, `"pt":{`, `"es":{`, `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1604-lang"} {
		if !strings.Contains(pageHTML, s) { t.Errorf("page missing %s", s) }
	}
	// same i18n keys in the three dictionaries: each key appears 3 times
	keys := regexp.MustCompile(`"([a-zA-Z]+)":`).FindAllStringSubmatch(pageHTML, -1)
	count := map[string]int{}
	for _, k := range keys { count[k[1]]++ }
	for _, k := range []string{"title", "subtitle", "hero", "note", "run", "demo", "input", "result", "waiting"} {
		if count[k] != 3 { t.Errorf("i18n key %s appears %d times, want 3", k, count[k]) }
	}
}

func TestReadmesLinked(t *testing.T) {
	en, err := os.ReadFile("README.md"); if err != nil { t.Fatal(err) }
	for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
		if !strings.Contains(string(en), link) { t.Errorf("README.md missing %s", link) }
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		if !strings.Contains(string(b), "README.md") { t.Errorf("%s does not link back", f) }
	}
}



func TestHealthAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente": "ara1604"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 { t.Fatalf("demo: %d", rec.Code) }
}
