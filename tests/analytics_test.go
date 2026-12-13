package tests

import (
	"devtree/internal/app"

	"slices"
	"testing"
	"time"
)

func TestGoBackendAnalytics(t *testing.T) {
	example, codes, progress := loadGoBackendExample(t)
	moscow := time.FixedZone("MSK", 3*60*60)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, moscow)
	want := app.ProgressSummary{
		TotalCount: example.Expected.TotalCount, StudiedCount: example.Expected.StudiedCount,
		FirstToday: 0, FirstLast7: 3, ForecastNext7: 3,
	}
	if got := app.SummarizeProgress(codes, progress, now); got != want {
		t.Errorf("app.SummarizeProgress() = %+v, want %+v", got, want)
	}
	if got, want := app.RankProblemSkills(codes, progress), []string{"rest", "json"}; !slices.Equal(got, want) {
		t.Errorf("app.RankProblemSkills() = %v, want %v", got, want)
	}
}

func TestProgressCalendarWindow(t *testing.T) {
	moscow := time.FixedZone("MSK", 3*60*60)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, moscow)
	// 21:00 UTC is midnight the next day in Moscow.
	firstOfWindow := time.Date(2026, 11, 29, 21, 0, 0, 0, time.UTC)
	tooOld := firstOfWindow.Add(-time.Second)
	firstToday := time.Date(2026, 12, 5, 21, 0, 0, 0, time.UTC)
	future := now.Add(time.Second)
	codes := []string{"old", "boundary", "today", "future", "missing"}
	progress := map[string]app.SkillProgress{
		"old":      {Status: "studied", FirstStudiedAt: &tooOld},
		"boundary": {Status: "needs_practice", FirstStudiedAt: &firstOfWindow},
		"today":    {Status: "studied", FirstStudiedAt: &firstToday},
		"future":   {Status: "started", FirstStudiedAt: &future},
	}
	want := app.ProgressSummary{TotalCount: 5, StudiedCount: 2, FirstToday: 1, FirstLast7: 2, ForecastNext7: 2}
	if got := app.SummarizeProgress(codes, progress, now); got != want {
		t.Errorf("app.SummarizeProgress() = %+v, want %+v", got, want)
	}
}

func TestForecastLimitedByRemainingSkills(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	codes := []string{"go", "http", "rest"}
	progress := map[string]app.SkillProgress{
		"go":   {Status: "studied", FirstStudiedAt: &now},
		"http": {Status: "studied", FirstStudiedAt: &now},
	}
	if got := app.SummarizeProgress(codes, progress, now).ForecastNext7; got != 1 {
		t.Errorf("forecast = %d, want 1", got)
	}
}
