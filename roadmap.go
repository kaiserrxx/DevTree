package main

import "fmt"

type skillDependency struct {
	SkillCode        string `json:"skill_code"`
	PrerequisiteCode string `json:"prerequisite_code"`
}

// buildRoadmap returns the skills still needed for target, with prerequisites first.
// Progress is optional. Missing statuses are treated as not started.
func buildRoadmap(target string, skillCodes []string, dependencies []skillDependency, statuses map[string]string) ([]string, error) {
	knownSkills := make(map[string]bool, len(skillCodes))
	for _, code := range skillCodes {
		knownSkills[code] = true
	}

	prerequisites := make(map[string][]string)
	for _, dependency := range dependencies {
		code := dependency.SkillCode
		prerequisites[code] = append(prerequisites[code], dependency.PrerequisiteCode)
	}

	type visitState uint8
	const (
		visiting visitState = iota + 1
		visited
	)
	states := make(map[string]visitState)
	route := make([]string, 0)

	var visit func(string) error
	visit = func(code string) error {
		if !knownSkills[code] {
			return fmt.Errorf("неизвестный навык %q", code)
		}
		switch states[code] {
		case visiting:
			return fmt.Errorf("цикл зависимостей у навыка %q", code)
		case visited:
			return nil
		}

		states[code] = visiting
		for _, prerequisite := range prerequisites[code] {
			if err := visit(prerequisite); err != nil {
				return err
			}
		}
		states[code] = visited

		if statuses[code] != "studied" {
			route = append(route, code)
		}
		return nil
	}

	if err := visit(target); err != nil {
		return nil, err
	}
	return route, nil
}
