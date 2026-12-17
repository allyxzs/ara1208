package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func demoInput(t *testing.T) Input {
	t.Helper()
	var in Input
	if err := json.Unmarshal([]byte(demoJSON), &in); err != nil {
		t.Fatal(err)
	}
	return in
}

func TestDemoSummary(t *testing.T) {
	res, err := automate(demoInput(t))
	if err != nil {
		t.Fatal(err)
	}
	s := res["summary"].(map[string]any)
	if s["total"] != 6 || s["auto_drafted"] != 5 || s["needs_human"] != 1 {
		t.Fatalf("summary = %v", s)
	}
	if s["coverage_pct"] != 83.3 || s["est_minutes_saved"] != 20 {
		t.Fatalf("coverage/minutes = %v", s)
	}
}

func TestCategoriesTrilingual(t *testing.T) {
	res, _ := automate(demoInput(t))
	by := res["by_category"].(map[string]int)
	for _, c := range []string{"billing", "password", "shipping", "cancellation", "technical", "other"} {
		if by[c] != 1 {
			t.Fatalf("category %s = %d (%v)", c, by[c], by)
		}
	}
	items := res["items"].([]map[string]any)
	last := items[len(items)-1]
	if last["category"] != "other" || last["level"] != "warning" {
		t.Fatalf("unmatched must be last/warning: %v", last)
	}
	if !strings.Contains(items[0]["detail"].(string), "Thanks for") {
		t.Fatalf("draft missing: %v", items[0])
	}
}

func TestInvalid(t *testing.T) {
	if _, err := automate(Input{}); err == nil {
		t.Fatal("empty must error")
	}
	if _, err := automate(Input{Messages: []Message{{ID: "X"}}}); err == nil {
		t.Fatal("blank text must error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.HasPrefix(graficoSVG(), "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
	if !strings.Contains(graficoSVG(), "#e879f9") {
		t.Fatal("magenta missing")
	}
}

func TestRoutes(t *testing.T) {
	h := handler()
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	if rec := get("/api/health"); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":12080`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body)
	}
	if rec := get("/api/demo"); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"auto_drafted":5`) {
		t.Fatalf("demo %d %s", rec.Code, rec.Body)
	}
	if rec := get("/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1208") {
		t.Fatalf("page %d", rec.Code)
	}
	if rec := get("/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("404 got %d", rec.Code)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/automate", strings.NewReader(demoJSON)))
	if rec.Code != 200 {
		t.Fatalf("post %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/automate", strings.NewReader("{}")))
	if rec.Code != 400 {
		t.Fatalf("bad post %d", rec.Code)
	}
}

func TestI18nParitySelectorReadmes(t *testing.T) {
	m := regexp.MustCompile(`(?s)id="i18n-data"[^>]*>(.*?)</script>`).FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("i18n JSON missing")
	}
	var data map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &data); err != nil {
		t.Fatal(err)
	}
	if len(data) != 3 {
		t.Fatalf("langs %v", data)
	}
	for lang, dict := range data {
		if len(dict) != len(data["en"]) {
			t.Fatalf("%s keys %d != en %d", lang, len(dict), len(data["en"]))
		}
		for k, v := range dict {
			if _, ok := data["en"][k]; !ok || strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s parity/empty", lang, k)
			}
		}
		if !strings.Contains(pageHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("selector %s", lang)
		}
	}
	for _, want := range []string{`localStorage.getItem("ara1208-lang") || "en"`,
		`localStorage.setItem("ara1208-lang"`, `<html lang="en">`} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	if strings.Contains(pageHTML, "https://") || strings.Contains(pageHTML, "http://cdn") {
		t.Fatal("external resource in page")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(text[:400], other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(text, "assets/demo.gif") || !strings.Contains(text, "127.0.0.1:12080") {
			t.Fatalf("%s missing demo/port", f)
		}
	}
}
