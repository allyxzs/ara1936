// ARA 1936 Meal Prep Week Planner — core logic (local, offline, stdlib only).
package main

import (
	"fmt"
	"sort"
	"strings"
)

const port = 19360
const accent = "#fb923c"
const nameEN = "Meal Prep Week Planner"

var dayOrder = map[string]int{"Mon": 0, "Tue": 1, "Wed": 2, "Thu": 3, "Fri": 4, "Sat": 5, "Sun": 6}

// FridgeWindowDays is the planning rule of thumb: cooked meals kept in the
// fridge should be eaten within this many days, otherwise freeze them.
const FridgeWindowDays = 4

type Ingredient struct {
	Name string  `json:"name"`
	Qty  float64 `json:"qty"`
	Unit string  `json:"unit"`
}

type Meal struct {
	Day        string       `json:"day"`
	Name       string       `json:"name"`
	Minutes    int          `json:"minutes"`
	Servings   int          `json:"servings"`
	Storage    string       `json:"storage"` // fridge | freezer
	EatInDays  int          `json:"eat_in_days"`
	Ingredients []Ingredient `json:"ingredients"`
}

type Input struct {
	Meals []Meal `json:"meals"`
}

type Row struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Value  float64 `json:"value"`
	Tag    string  `json:"tag"`
}

type Summary struct {
	MealsCount   int
	TotalMinutes int
	Containers   int
	Shopping     []Ingredient
	Warnings     int
	Rows         []Row
}

func mealTag(m Meal) string {
	if m.Storage == "fridge" && m.EatInDays > FridgeWindowDays {
		return "freeze"
	}
	return "ok_status"
}

func plan(in Input) (Summary, error) {
	if len(in.Meals) == 0 {
		return Summary{}, fmt.Errorf("no meals")
	}
	meals := append([]Meal(nil), in.Meals...)
	for _, m := range meals {
		if _, ok := dayOrder[m.Day]; !ok {
			return Summary{}, fmt.Errorf("%s day must be Mon..Sun", m.Name)
		}
		if strings.TrimSpace(m.Name) == "" {
			return Summary{}, fmt.Errorf("meal name is empty")
		}
		if m.Minutes <= 0 || m.Servings <= 0 {
			return Summary{}, fmt.Errorf("%s minutes and servings must be > 0", m.Name)
		}
		if m.Storage != "fridge" && m.Storage != "freezer" {
			return Summary{}, fmt.Errorf("%s storage must be fridge or freezer", m.Name)
		}
		if m.EatInDays < 0 {
			return Summary{}, fmt.Errorf("%s eat_in_days must be >= 0", m.Name)
		}
		for _, ing := range m.Ingredients {
			if ing.Qty <= 0 || strings.TrimSpace(ing.Name) == "" || strings.TrimSpace(ing.Unit) == "" {
				return Summary{}, fmt.Errorf("%s has an invalid ingredient", m.Name)
			}
		}
	}
	sort.SliceStable(meals, func(i, j int) bool { return dayOrder[meals[i].Day] < dayOrder[meals[j].Day] })

	shop := map[string]*Ingredient{}
	var s Summary
	s.MealsCount = len(meals)
	for _, m := range meals {
		s.TotalMinutes += m.Minutes
		s.Containers += m.Servings
		if mealTag(m) == "freeze" {
			s.Warnings++
		}
		for _, ing := range m.Ingredients {
			key := strings.ToLower(ing.Name) + "|" + ing.Unit
			if cur, ok := shop[key]; ok {
				cur.Qty += ing.Qty
			} else {
				cp := ing
				shop[key] = &cp
			}
		}
		s.Rows = append(s.Rows, Row{
			Name:   m.Day + " · " + m.Name,
			Detail: fmt.Sprintf("%d min · %d servings · %s · eat in %dd", m.Minutes, m.Servings, m.Storage, m.EatInDays),
			Value:  float64(m.Minutes),
			Tag:    mealTag(m),
		})
	}
	for _, ing := range shop {
		s.Shopping = append(s.Shopping, *ing)
	}
	sort.Slice(s.Shopping, func(i, j int) bool {
		if s.Shopping[i].Name == s.Shopping[j].Name {
			return s.Shopping[i].Unit < s.Shopping[j].Unit
		}
		return s.Shopping[i].Name < s.Shopping[j].Name
	})
	return s, nil
}

func demoInput() Input {
	ing := func(name string, qty float64, unit string) Ingredient { return Ingredient{name, qty, unit} }
	return Input{Meals: []Meal{
		{"Mon", "Chicken rice bowls", 45, 4, "fridge", 0, []Ingredient{ing("chicken", 800, "g"), ing("rice", 400, "g"), ing("broccoli", 300, "g")}},
		{"Tue", "Pasta bake", 35, 4, "fridge", 1, []Ingredient{ing("pasta", 500, "g"), ing("tomato", 400, "g"), ing("cheese", 150, "g")}},
		{"Wed", "Bean soup", 50, 6, "freezer", 2, []Ingredient{ing("beans", 600, "g"), ing("carrot", 300, "g"), ing("onion", 200, "g")}},
		{"Thu", "Stir fry", 30, 4, "fridge", 3, []Ingredient{ing("chicken", 400, "g"), ing("broccoli", 200, "g"), ing("rice", 300, "g")}},
		{"Fri", "Salmon trays", 40, 4, "fridge", 5, []Ingredient{ing("salmon", 600, "g"), ing("potato", 800, "g")}},
		{"Sat", "Chickpea curry", 55, 6, "freezer", 6, []Ingredient{ing("chickpea", 500, "g"), ing("tomato", 400, "g"), ing("rice", 300, "g")}},
		{"Sun", "Omelette prep", 20, 4, "fridge", 1, []Ingredient{ing("eggs", 8, "un"), ing("cheese", 100, "g"), ing("spinach", 200, "g")}},
	}}
}

func summaryJSON(s Summary) map[string]any {
	shopping := make([]map[string]any, 0, len(s.Shopping))
	for _, ing := range s.Shopping {
		shopping = append(shopping, map[string]any{"name": ing.Name, "qty": ing.Qty, "unit": ing.Unit})
	}
	return map[string]any{
		"kpis":       []string{fmt.Sprint(s.MealsCount), fmt.Sprint(s.TotalMinutes), fmt.Sprint(len(s.Shopping))},
		"rows":       s.Rows,
		"shopping":   shopping,
		"containers": s.Containers,
		"warnings":   s.Warnings,
	}
}

func show(s Summary, lang string) {
	title := "ARA 1936 — Meal Prep Week Planner (demo, 2026-12-18)"
	if lang == "pt" {
		title = "ARA 1936 — Planejador Semanal de Marmitas (demo, 2026-12-18)"
	} else if lang == "es" {
		title = "ARA 1936 — Planificador Semanal de Preparación de Comidas (demo, 2026-12-18)"
	}
	fmt.Println(title)
	for _, r := range s.Rows {
		fmt.Printf("- %-28s %5.0f min  %-9s %s\n", r.Name, r.Value, r.Tag, r.Detail)
	}
	parts := make([]string, 0, len(s.Shopping))
	for _, ing := range s.Shopping {
		parts = append(parts, fmt.Sprintf("%s %g%s", ing.Name, ing.Qty, ing.Unit))
	}
	fmt.Printf("Shopping (%d): %s\n", len(s.Shopping), strings.Join(parts, ", "))
	fmt.Printf("%d meals · %d prep minutes · %d containers · %d storage warning(s)\n",
		s.MealsCount, s.TotalMinutes, s.Containers, s.Warnings)
}
