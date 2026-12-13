package tests

import (
	"devtree/internal/app"
	"slices"
	"testing"
	"time"
)

// Каждый статус влияет на три разных результата. Сверяем их вместе.
func TestStatusRules(t *testing.T) {
	for _, tc := range []struct {
		status    string
		studied   int
		remaining int
		problem   bool
	}{
		{"not_started", 0, 1, false},
		{"started", 0, 1, false},
		{"almost_done", 0, 1, false},
		{"studied", 1, 0, false},
		{"needs_practice", 0, 1, true},
		{"not_understood", 0, 1, true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			codes := []string{"go"}
			progress := map[string]app.SkillProgress{"go": {Status: tc.status}}
			route, err := app.BuildRoadmap("go", codes, nil, map[string]string{"go": tc.status})
			if err != nil || len(route) != tc.remaining {
				t.Fatalf("оставшиеся шаги %v, ошибка %v", route, err)
			}
			summary := app.SummarizeProgress(codes, progress, time.Time{})
			if summary.StudiedCount != tc.studied {
				t.Errorf("изучено %d, ожидалось %d", summary.StudiedCount, tc.studied)
			}
			problems := app.RankProblemSkills(codes, progress)
			if slices.Contains(problems, "go") != tc.problem {
				t.Errorf("список повторения %v", problems)
			}
		})
	}
}

func TestAllTrackGoals(t *testing.T) {
	for _, tc := range []struct{ track, goal string }{
		{"go-backend", "deploy"}, {"go-fullstack", "go-fullstack"},
		{"python-backend", "python-backend"}, {"python-fullstack", "python-fullstack"},
	} {
		t.Run(tc.track, func(t *testing.T) {
			catalog := app.AnalyticsCatalog{
				Track: tc.track, Codes: []string{"other", "terminal", tc.goal},
				Dependencies: []app.SkillDependency{{SkillCode: tc.goal, PrerequisiteCode: "terminal"}},
				Progress:     map[string]app.SkillProgress{"terminal": {Status: "studied"}},
			}
			got, err := app.RouteSkillCodes(catalog)
			if err != nil || !slices.Equal(got, []string{"terminal", tc.goal}) {
				t.Fatalf("состав цели %v, ошибка %v", got, err)
			}
		})
	}
}

func TestEmptyProgress(t *testing.T) {
	got := app.SummarizeProgress(nil, nil, time.Time{})
	if got != (app.ProgressSummary{}) {
		t.Fatalf("пустой каталог: %+v", got)
	}
	if route, err := app.BuildRoadmap("missing", nil, nil, nil); err == nil || len(route) > 0 {
		t.Fatal("неизвестная цель принята")
	}
}
