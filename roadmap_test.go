package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestBuildRoadmapGoBackend(t *testing.T) {
	data, err := os.ReadFile("testdata/go_backend.json")
	if err != nil {
		t.Fatal(err)
	}
	var example struct {
		Target string `json:"target_skill_code"`
		Skills []struct {
			Code string `json:"code"`
		} `json:"skills"`
		Dependencies []skillDependency `json:"dependencies"`
		Progress     []struct {
			SkillCode string `json:"skill_code"`
			Status    string `json:"status"`
		} `json:"progress"`
		Expected struct {
			Route []string `json:"route"`
		} `json:"expected"`
	}
	if err := json.Unmarshal(data, &example); err != nil {
		t.Fatal(err)
	}

	skillCodes := make([]string, 0, len(example.Skills))
	for _, skill := range example.Skills {
		skillCodes = append(skillCodes, skill.Code)
	}
	statuses := make(map[string]string, len(example.Progress))
	for _, progress := range example.Progress {
		statuses[progress.SkillCode] = progress.Status
	}

	route, err := buildRoadmap(example.Target, skillCodes, example.Dependencies, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(route, example.Expected.Route) {
		t.Errorf("route = %v, want %v", route, example.Expected.Route)
	}
}

func TestBuildRoadmapSharedPrerequisite(t *testing.T) {
	skills := []string{"go", "http", "json", "rest"}
	dependencies := []skillDependency{
		{SkillCode: "rest", PrerequisiteCode: "http"},
		{SkillCode: "rest", PrerequisiteCode: "json"},
		{SkillCode: "http", PrerequisiteCode: "go"},
		{SkillCode: "json", PrerequisiteCode: "go"},
	}
	route, err := buildRoadmap("rest", skills, dependencies, map[string]string{"http": "studied"})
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
		dependencies []skillDependency
	}{
		{
			name: "unknown prerequisite",
			dependencies: []skillDependency{
				{SkillCode: "http", PrerequisiteCode: "missing"},
			},
		},
		{
			name: "cycle",
			dependencies: []skillDependency{
				{SkillCode: "http", PrerequisiteCode: "go"},
				{SkillCode: "go", PrerequisiteCode: "http"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if route, err := buildRoadmap("http", skills, test.dependencies, nil); err == nil {
				t.Errorf("buildRoadmap() = %v, want an error", route)
			}
		})
	}
}
