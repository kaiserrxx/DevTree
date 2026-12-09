package main

import "time"

type skillProgress struct {
	Status         string     `json:"status"`
	FirstStudiedAt *time.Time `json:"first_studied_at"`
}

type progressSummary struct {
	TotalCount    int
	StudiedCount  int
	FirstToday    int
	FirstLast7    int
	ForecastNext7 int
}

// summarizeProgress uses the calendar in now's time zone, including today in the seven-day window.
// skillCodes is the catalog of unique skill codes for this profile's progress.
func summarizeProgress(skillCodes []string, progress map[string]skillProgress, now time.Time) progressSummary {
	year, month, day := now.Date()
	startOfToday := time.Date(year, month, day, 0, 0, 0, 0, now.Location())
	startOfWindow := startOfToday.AddDate(0, 0, -6)
	summary := progressSummary{TotalCount: len(skillCodes)}

	for _, code := range skillCodes {
		skill := progress[code]
		if skill.Status == "studied" {
			summary.StudiedCount++
		}
		first := skill.FirstStudiedAt
		if first == nil || first.Before(startOfWindow) || first.After(now) {
			continue
		}
		summary.FirstLast7++
		if !first.Before(startOfToday) {
			summary.FirstToday++
		}
	}

	remaining := summary.TotalCount - summary.StudiedCount
	summary.ForecastNext7 = min(summary.FirstLast7, remaining)
	return summary
}

// rankProblemSkills keeps catalog order among skills with the same status.
func rankProblemSkills(skillCodes []string, progress map[string]skillProgress) []string {
	notUnderstood := make([]string, 0)
	var needsPractice []string
	for _, code := range skillCodes {
		switch progress[code].Status {
		case "not_understood":
			notUnderstood = append(notUnderstood, code)
		case "needs_practice":
			needsPractice = append(needsPractice, code)
		}
	}
	return append(notUnderstood, needsPractice...)
}
