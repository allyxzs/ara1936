package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	s, err := plan(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if s.MealsCount != 7 || s.TotalMinutes != 275 || len(s.Shopping) != 14 {
		t.Fatalf("got %d meals %d min %d shopping", s.MealsCount, s.TotalMinutes, len(s.Shopping))
	}
	if s.Containers != 32 || s.Warnings != 1 {
		t.Fatalf("containers %d warnings %d", s.Containers, s.Warnings)
	}
}

func TestShoppingAggregation(t *testing.T) {
	s, _ := plan(demoInput())
	byName := map[string]float64{}
	for _, ing := range s.Shopping {
		byName[ing.Name] = ing.Qty
	}
	if byName["chicken"] != 1200 || byName["rice"] != 1000 || byName["cheese"] != 250 {
		t.Fatalf("aggregation wrong: %v", byName)
	}
}

func TestFreezeWarningRule(t *testing.T) {
	late := Meal{Day: "Fri", Name: "x", Minutes: 10, Servings: 1, Storage: "fridge", EatInDays: 5}
	soon := late
	soon.EatInDays = 4
	frozen := late
	frozen.Storage = "freezer"
	if mealTag(late) != "freeze" || mealTag(soon) != "ok_status" || mealTag(frozen) != "ok_status" {
		t.Fatal("freeze rule wrong")
	}
}

func TestWeekOrderAndValidation(t *testing.T) {
	in := demoInput()
	in.Meals[0], in.Meals[6] = in.Meals[6], in.Meals[0]
	s, err := plan(in)
	if err != nil || !strings.HasPrefix(s.Rows[0].Name, "Mon") {
		t.Fatalf("order: %v %v", err, s.Rows[0].Name)
	}
	bad := demoInput()
	bad.Meals[0].Day = "Xyz"
	if _, err := plan(bad); err == nil {
		t.Fatal("expected day error")
	}
	bad = demoInput()
	bad.Meals[0].Storage = "pantry"
	if _, err := plan(bad); err == nil {
		t.Fatal("expected storage error")
	}
	if _, err := plan(Input{}); err == nil {
		t.Fatal("expected empty error")
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), nameEN) {
		t.Fatal("chart not deterministic")
	}
}

func TestHealthAndDemoAPI(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil || health["agente"] != "ara1936" {
		t.Fatalf("health: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil || demo["kpis"] == nil {
		t.Fatalf("demo: %s", rec.Body.String())
	}
	body := strings.NewReader(`{"meals":[{"day":"Mon","name":"Soup","minutes":30,"servings":2,"storage":"fridge","eat_in_days":1,"ingredients":[]}]}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/prep", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("prep status %d: %s", rec.Code, rec.Body.String())
	}
}

func dictKeys(lang string) []string {
	marker := `"` + lang + `":{`
	i := strings.Index(page, marker)
	if i < 0 {
		return nil
	}
	seg := page[i+len(marker):]
	end := len(seg)
	for _, marker := range []string{`},"`, "}};"} {
		if j := strings.Index(seg, marker); j >= 0 && j < end {
			end = j
		}
	}
	seg = seg[:end]
	re := regexp.MustCompile(`"([A-Za-z0-9_]+)":"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(seg, -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1936-lang"} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	en, pt, es := dictKeys("en"), dictKeys("pt"), dictKeys("es")
	if len(en) < 13 || strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("dict keys differ: %v %v %v", en, pt, es)
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	en, err1 := os.ReadFile("README.md")
	pt, err2 := os.ReadFile("README.pt-BR.md")
	es, err3 := os.ReadFile("README.es.md")
	if err1 != nil || err2 != nil || err3 != nil {
		t.Fatal("missing README")
	}
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") ||
		!strings.Contains(string(pt), "README.md") || !strings.Contains(string(es), "README.md") {
		t.Fatal("READMEs do not link each other")
	}
}
