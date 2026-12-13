package tests

import (
	"devtree/internal/app"

	"encoding/json"
	"os"
	"slices"
	"testing"
)

type goBackendExample struct {
	Target string `json:"target_skill_code"`
	Skills []struct {
		Code string `json:"code"`
	} `json:"skills"`
	Dependencies []app.SkillDependency `json:"dependencies"`
	Progress     []struct {
		SkillCode string `json:"skill_code"`
		app.SkillProgress
	} `json:"progress"`
	Expected struct {
		Route        []string `json:"route"`
		StudiedCount int      `json:"studied_count"`
		TotalCount   int      `json:"total_count"`
	} `json:"expected"`
}

func loadGoBackendExample(t *testing.T) (goBackendExample, []string, map[string]app.SkillProgress) {
	t.Helper()
	data, err := os.ReadFile("tests/testdata/go_backend.json")
	if err != nil {
		t.Fatal(err)
	}
	var example goBackendExample
	if err := json.Unmarshal(data, &example); err != nil {
		t.Fatal(err)
	}

	skillCodes := make([]string, 0, len(example.Skills))
	for _, skill := range example.Skills {
		skillCodes = append(skillCodes, skill.Code)
	}
	progressBySkill := make(map[string]app.SkillProgress, len(example.Progress))
	for _, progress := range example.Progress {
		progressBySkill[progress.SkillCode] = progress.SkillProgress
	}
	return example, skillCodes, progressBySkill
}

func TestBuildRoadmapGoBackend(t *testing.T) {
	example, skillCodes, progressBySkill := loadGoBackendExample(t)
	statuses := make(map[string]string, len(progressBySkill))
	for code, progress := range progressBySkill {
		statuses[code] = progress.Status
	}

	route, err := app.BuildRoadmap(example.Target, skillCodes, example.Dependencies, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(route, example.Expected.Route) {
		t.Errorf("route = %v, want %v", route, example.Expected.Route)
	}
}

func TestBuildRoadmapSharedPrerequisite(t *testing.T) {
	skills := []string{"go", "http", "json", "rest"}
	dependencies := []app.SkillDependency{
		{SkillCode: "rest", PrerequisiteCode: "http"},
		{SkillCode: "rest", PrerequisiteCode: "json"},
		{SkillCode: "http", PrerequisiteCode: "go"},
		{SkillCode: "json", PrerequisiteCode: "go"},
	}
	route, err := app.BuildRoadmap("rest", skills, dependencies, map[string]string{"http": "studied"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"go", "json", "rest"}
	if !slices.Equal(route, want) {
		t.Errorf("route = %v, want %v", route, want)
	}
}

func TestBuildRoadmapRejectsInvalidDependencies(t *testing.T) {
	skills := []string{"go", "http"}
	tests := []struct {
		name         string
		dependencies []app.SkillDependency
	}{
		{
			name: "unknown prerequisite",
			dependencies: []app.SkillDependency{
				{SkillCode: "http", PrerequisiteCode: "missing"},
			},
		},
		{
			name: "cycle",
			dependencies: []app.SkillDependency{
				{SkillCode: "http", PrerequisiteCode: "go"},
				{SkillCode: "go", PrerequisiteCode: "http"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if route, err := app.BuildRoadmap("http", skills, test.dependencies, nil); err == nil {
				t.Errorf("app.BuildRoadmap() = %v, want an error", route)
			}
		})
	}
}
