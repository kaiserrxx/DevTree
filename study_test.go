package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudyPages(t *testing.T) {
	lessons, err := loadLessons()
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 24 {
		t.Fatalf("уроков = %d, ожидалось 24", len(lessons))
	}
	catalog := analyticsCatalog{
		Codes: []string{"go", "terminal"},
		Skills: map[string]analyticsSkill{
			"go":       {Code: "go", Name: "Go", Description: "Освой функции и структуры."},
			"terminal": {Code: "terminal", Name: "Терминал и Linux"},
		},
		Dependencies: []skillDependency{{SkillCode: "go", PrerequisiteCode: "terminal"}},
		Progress:     map[string]skillProgress{"terminal": {Status: "studied"}},
	}
	pages := studyPages{
		loadCatalog: func(context.Context) (analyticsCatalog, error) {
			return catalog, nil
		},
		lessons:   lessons,
		treePage:  template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
		learnPage: template.Must(template.ParseFiles("templates/learning.html", "templates/site_nav.html")),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", pages.tree)
	mux.HandleFunc("GET /learn", pages.learn)
	mux.HandleFunc("GET /learn/{skill}", pages.learn)
	mux.HandleFunc("GET /logout", logoutConfirmation(template.Must(template.ParseFiles("templates/logout_confirmation.html"))))

	for _, tc := range []struct {
		path string
		want int
		text string
	}{
		{"/", http.StatusOK, "Изучено <strong>1 из 2"},
		{"/?skill=go", http.StatusOK, `href="/learn/go">Начать изучение`},
		{"/?skill=go", http.StatusOK, "Сначала изучи этот навык, чтобы усвоить необходимое"},
		{"/?skill=missing", http.StatusNotFound, ""},
		{"/learn", http.StatusOK, `href="/learn/terminal"`},
		{"/learn/go", http.StatusOK, "func OpenTasks"},
		{"/learn/go", http.StatusOK, "Самопроверка"},
		{"/learn/http", http.StatusNotFound, ""},
		{"/logout?from=profile", http.StatusOK, `href="/profile">Нет`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.want {
				t.Fatalf("статус = %d, ожидался %d; ответ: %s", response.Code, tc.want, response.Body)
			}
			if !strings.Contains(response.Body.String(), tc.text) {
				t.Errorf("в ответе не найдено %q", tc.text)
			}
		})
	}
}

func TestSkillMapShowsEachSkillOnce(t *testing.T) {
	terminal := &studyNode{analyticsSkill: analyticsSkill{Code: "terminal"}}
	goBasics := &studyNode{
		analyticsSkill: analyticsSkill{Code: "go"},
		Prerequisites:  []analyticsSkill{terminal.analyticsSkill},
	}
	project := &studyNode{analyticsSkill: analyticsSkill{Code: "custom-project"}}

	rows := buildSkillMap([]studyGroup{{Nodes: []*studyNode{project, goBasics, terminal}}}, "Go Backend", 4)
	if len(rows) != 5 || rows[0].Title != "Старт" || !rows[0].First {
		t.Fatalf("ожидалась карта с начальной точкой и пятью рядами, получено %d", len(rows))
	}
	if rows[1].Columns != 2 || rows[1].Skills[0] != terminal || rows[1].Skills[1] != goBasics {
		t.Fatal("терминал и Go должны отображаться в первом ряду")
	}
	if rows[2].Title != "Другие навыки" || len(rows[3].Skills) != 1 || rows[3].Skills[0] != project {
		t.Fatal("дополнительный навык должен появиться на карте ровно один раз")
	}
	if rows[4].Title != "Go Backend" || !rows[4].Last {
		t.Fatal("выбранное направление должно быть конечной точкой")
	}
}
