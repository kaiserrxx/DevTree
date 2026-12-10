package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyticsPageShowsRemainingRoute(t *testing.T) {
	example, codes, progress := loadGoBackendExample(t)
	skills := make(map[string]analyticsSkill, len(codes))
	for _, code := range codes {
		skills[code] = analyticsSkill{Code: code, Name: code}
	}

	tmpl, err := template.ParseFiles("templates/analytics.html", "templates/site_nav.html")
	if err != nil {
		t.Fatalf("не удалось загрузить шаблоны аналитики: %v", err)
	}
	if tmpl.Lookup("site-nav") == nil {
		t.Fatal("шаблон site-nav отсутствует в templates/site_nav.html")
	}
	handler := analyticsHandler(tmpl, func(context.Context) (analyticsCatalog, error) {
		return analyticsCatalog{
			Codes:        codes,
			Skills:       skills,
			Dependencies: example.Dependencies,
			Progress:     progress,
		}, nil
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/analytics?skill=rest", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, `<a href="/analytics" aria-current="page">`) {
		t.Error("ожидалась активная вкладка аналитики в меню")
	}
	if !strings.Contains(body, "<li>json</li><li>rest</li>") {
		t.Error("ожидался маршрут JSON → REST API")
	}
}

func TestAnalyticsPageIndependentLearningHasNoAutomaticGoal(t *testing.T) {
	tmpl := template.Must(template.ParseFiles("templates/analytics.html", "templates/site_nav.html"))
	handler := analyticsHandler(tmpl, func(context.Context) (analyticsCatalog, error) {
		return analyticsCatalog{
			Track: "self",
			Codes: []string{"go", "rest"},
			Skills: map[string]analyticsSkill{
				"go":   {Code: "go", Name: "Go"},
				"rest": {Code: "rest", Name: "REST API"},
			},
			Progress: map[string]skillProgress{"go": {Status: "studied"}},
		}, nil
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/analytics", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	for _, text := range []string{"При самостоятельном обучении обязательной цели нет", "Статистика всех навыков", "Изучено сейчас — 1 из 2"} {
		if !strings.Contains(body, text) {
			t.Errorf("page does not contain %q", text)
		}
	}
	if strings.Contains(body, `<ol class="analytics-list">`) {
		t.Error("independent learning should not show a route until a skill is chosen")
	}
}

func TestAnalyticsPageCountsOnlyChosenTrack(t *testing.T) {
	catalog := analyticsCatalog{
		Track: "go-backend",
		Codes: []string{"terminal", "go", "deploy", "python"},
		Skills: map[string]analyticsSkill{
			"terminal": {Code: "terminal", Name: "Терминал"},
			"go":       {Code: "go", Name: "Go"},
			"deploy":   {Code: "deploy", Name: "Деплой"},
			"python":   {Code: "python", Name: "Python"},
		},
		Dependencies: []skillDependency{
			{SkillCode: "go", PrerequisiteCode: "terminal"},
			{SkillCode: "deploy", PrerequisiteCode: "go"},
		},
		Progress: map[string]skillProgress{
			"terminal": {Status: "studied"},
			"python":   {Status: "studied"},
		},
	}
	tmpl := template.Must(template.ParseFiles("templates/analytics.html", "templates/site_nav.html"))
	handler := analyticsHandler(tmpl, func(context.Context) (analyticsCatalog, error) { return catalog, nil })

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/analytics", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, "Изучено сейчас — 1 из 3") {
		t.Fatal("an unrelated Python skill changed the Go track progress")
	}
	if !strings.Contains(body, "<li>Go</li><li>Деплой</li>") {
		t.Fatal("the route should contain only unstudied Go track skills")
	}
}
