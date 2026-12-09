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
