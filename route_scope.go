package main

// routeSkillCodes returns the skills used to measure progress for the chosen track.
// Independent learning uses the whole catalog.
func routeSkillCodes(catalog analyticsCatalog) ([]string, error) {
	goal := findCareerTrack(catalog.Track).Goal
	if goal == "" {
		return catalog.Codes, nil
	}
	return buildRoadmap(goal, catalog.Codes, catalog.Dependencies, nil)
}
