package tests

import (
	"devtree/internal/app"

	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudyPages(t *testing.T) {
	lessons, err := app.LoadLessons()
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 24 {
		t.Fatalf("уроков = %d, ожидалось 24", len(lessons))
	}
	catalog := app.AnalyticsCatalog{
		Codes: []string{"go", "terminal"},
		Skills: map[string]app.AnalyticsSkill{
			"go":       {Code: "go", Name: "Go", Description: "Освой функции и структуры."},
			"terminal": {Code: "terminal", Name: "Терминал и Linux"},
		},
		Dependencies: []app.SkillDependency{{SkillCode: "go", PrerequisiteCode: "terminal"}},
		Progress:     map[string]app.SkillProgress{"terminal": {Status: "studied"}},
	}
	pages := app.StudyPages{
		LoadCatalog: func(context.Context) (app.AnalyticsCatalog, error) {
			return catalog, nil
		},
		Lessons:   lessons,
		TreePage:  template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
		LearnPage: template.Must(template.ParseFiles("templates/learning.html", "templates/site_nav.html")),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", pages.Tree)
	mux.HandleFunc("GET /learn", pages.Learn)
	mux.HandleFunc("GET /learn/{skill}", pages.Learn)
	mux.HandleFunc("GET /logout", app.LogoutConfirmation(template.Must(template.ParseFiles("templates/logout_confirmation.html", "templates/site_nav.html"))))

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
	terminal := &app.StudyNode{AnalyticsSkill: app.AnalyticsSkill{Code: "terminal"}}
	goBasics := &app.StudyNode{
		AnalyticsSkill: app.AnalyticsSkill{Code: "go"},
		Prerequisites:  []app.AnalyticsSkill{terminal.AnalyticsSkill},
	}
	project := &app.StudyNode{AnalyticsSkill: app.AnalyticsSkill{Code: "custom-project"}}

	rows := app.BuildSkillMap([]app.StudyGroup{{Nodes: []*app.StudyNode{project, goBasics, terminal}}}, "Go Backend", 4)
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

func TestStudyTreeRecalculatesProgressForTrack(t *testing.T) {
	lessons, err := app.LoadLessons()
	if err != nil {
		t.Fatal(err)
	}
	catalog := app.AnalyticsCatalog{
		Codes: []string{"terminal", "git", "go", "python", "deploy", "python-backend"},
		Skills: map[string]app.AnalyticsSkill{
			"terminal":       {Code: "terminal", Name: "Терминал и Linux"},
			"git":            {Code: "git", Name: "Git и GitHub"},
			"go":             {Code: "go", Name: "Go"},
			"python":         {Code: "python", Name: "Основы Python"},
			"deploy":         {Code: "deploy", Name: "Деплой"},
			"python-backend": {Code: "python-backend", Name: "Python Backend"},
		},
		Dependencies: []app.SkillDependency{
			{SkillCode: "git", PrerequisiteCode: "terminal"},
			{SkillCode: "go", PrerequisiteCode: "terminal"},
			{SkillCode: "python", PrerequisiteCode: "terminal"},
			{SkillCode: "deploy", PrerequisiteCode: "go"},
			{SkillCode: "deploy", PrerequisiteCode: "git"},
			{SkillCode: "python-backend", PrerequisiteCode: "python"},
			{SkillCode: "python-backend", PrerequisiteCode: "git"},
		},
		Progress: map[string]app.SkillProgress{
			"terminal": {Status: "studied"},
			"go":       {Status: "studied"},
		},
	}
	pages := app.StudyPages{
		LoadCatalog: func(context.Context) (app.AnalyticsCatalog, error) { return catalog, nil },
		Lessons:     lessons,
		TreePage:    template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
	}

	tests := []struct {
		track        string
		progress     string
		visibleSkill string
		hiddenSkill  string
	}{
		{"go-backend", "Изучено <strong>2 из 4", "Деплой", "Основы Python"},
		{"python-backend", "Изучено <strong>1 из 4", "Основы Python", "Деплой"},
		{"self", "Изучено <strong>2 из 6", "Основы Python", ""},
	}
	for _, test := range tests {
		t.Run(test.track, func(t *testing.T) {
			catalog.Track = test.track
			response := httptest.NewRecorder()
			pages.Tree(response, httptest.NewRequest(http.MethodGet, "/", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("статус = %d, ответ: %s", response.Code, response.Body.String())
			}
			body := response.Body.String()
			if !strings.Contains(body, test.progress) || !strings.Contains(body, test.visibleSkill) {
				t.Fatalf("неверный прогресс или список навыков для %s", test.track)
			}
			if test.hiddenSkill != "" && strings.Contains(body, test.hiddenSkill) {
				t.Fatalf("лишний навык %s для %s", test.hiddenSkill, test.track)
			}
		})
	}
	if catalog.Progress["go"].Status != "studied" {
		t.Fatal("смена направления изменила сохранённый прогресс")
	}
}
