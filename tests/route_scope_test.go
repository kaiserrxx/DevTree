package tests

import (
	"devtree/internal/app"

	"slices"
	"testing"
	"time"
)

func TestRouteScopeChangesWithTrackButKeepsProgress(t *testing.T) {
	catalog := app.AnalyticsCatalog{
		Codes: []string{"terminal", "git", "go", "python", "http", "rest", "deploy", "python-backend"},
		Dependencies: []app.SkillDependency{
			{SkillCode: "git", PrerequisiteCode: "terminal"},
			{SkillCode: "go", PrerequisiteCode: "terminal"},
			{SkillCode: "python", PrerequisiteCode: "terminal"},
			{SkillCode: "http", PrerequisiteCode: "terminal"},
			{SkillCode: "rest", PrerequisiteCode: "go"},
			{SkillCode: "rest", PrerequisiteCode: "http"},
			{SkillCode: "deploy", PrerequisiteCode: "git"},
			{SkillCode: "deploy", PrerequisiteCode: "rest"},
			{SkillCode: "python-backend", PrerequisiteCode: "git"},
			{SkillCode: "python-backend", PrerequisiteCode: "python"},
			{SkillCode: "python-backend", PrerequisiteCode: "http"},
		},
		Progress: map[string]app.SkillProgress{
			"terminal": {Status: "studied"},
			"http":     {Status: "studied"},
			"go":       {Status: "studied"},
		},
	}

	catalog.Track = "go-backend"
	goCodes, err := app.RouteSkillCodes(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(goCodes, []string{"terminal", "git", "go", "http", "rest", "deploy"}) {
		t.Fatalf("Go route = %v", goCodes)
	}
	goSummary := app.SummarizeProgress(goCodes, catalog.Progress, time.Now())
	if goSummary.StudiedCount != 3 || goSummary.TotalCount != 6 {
		t.Fatalf("Go progress = %d/%d", goSummary.StudiedCount, goSummary.TotalCount)
	}

	catalog.Track = "python-backend"
	pythonCodes, err := app.RouteSkillCodes(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pythonCodes, []string{"terminal", "git", "python", "http", "python-backend"}) {
		t.Fatalf("Python route = %v", pythonCodes)
	}
	pythonSummary := app.SummarizeProgress(pythonCodes, catalog.Progress, time.Now())
	if pythonSummary.StudiedCount != 2 || pythonSummary.TotalCount != 5 {
		t.Fatalf("Python progress = %d/%d", pythonSummary.StudiedCount, pythonSummary.TotalCount)
	}
	if catalog.Progress["go"].Status != "studied" {
		t.Fatal("changing the track must not erase the Go progress")
	}

	catalog.Track = "self"
	selfCodes, err := app.RouteSkillCodes(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(selfCodes, catalog.Codes) {
		t.Fatalf("independent learning must include all skills: %v", selfCodes)
	}

	catalog.Track = "go-backend"
	for _, code := range goCodes {
		catalog.Progress[code] = app.SkillProgress{Status: "studied"}
	}
	statuses := make(map[string]string, len(goCodes))
	for _, code := range goCodes {
		statuses[code] = catalog.Progress[code].Status
	}
	remaining, err := app.BuildRoadmap("deploy", catalog.Codes, catalog.Dependencies, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("the completed track still has steps: %v", remaining)
	}
	complete := app.SummarizeProgress(goCodes, catalog.Progress, time.Now())
	if complete.StudiedCount != complete.TotalCount {
		t.Fatalf("completed track progress = %d/%d", complete.StudiedCount, complete.TotalCount)
	}
}
