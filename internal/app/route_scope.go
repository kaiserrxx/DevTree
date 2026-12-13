package app

// RouteSkillCodes returns the skills used to measure progress for the chosen track.
// Independent learning uses the whole catalog.
func RouteSkillCodes(catalog AnalyticsCatalog) ([]string, error) {
	goal := findCareerTrack(catalog.Track).Goal
	if goal == "" {
		return catalog.Codes, nil
	}
	return BuildRoadmap(goal, catalog.Codes, catalog.Dependencies, nil)
}
