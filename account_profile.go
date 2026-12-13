package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

func (a *accountHandlers) profilePage(page *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := ctx.Value(accountUserKey{}).(int64)

		var data struct {
			Track    careerTrack
			Name     string
			Email    string
			Percent  int
			Summary  progressSummary
			Problems []analyticsProblem
		}
		err := a.db.QueryRow(ctx, "SELECT name, email FROM public.users WHERE id = $1", userID).
			Scan(&data.Name, &data.Email)
		if err != nil {
			accountError(w, err)
			return
		}

		catalog, err := loadAnalyticsCatalog(ctx, a.db)
		if err != nil {
			accountError(w, err)
			return
		}
		data.Track = findCareerTrack(catalog.Track)
		routeCodes, err := routeSkillCodes(catalog)
		if err != nil {
			accountError(w, err)
			return
		}
		data.Summary = summarizeProgress(routeCodes, catalog.Progress, time.Now())
		if data.Summary.TotalCount > 0 {
			data.Percent = 100 * data.Summary.StudiedCount / data.Summary.TotalCount
		}
		for _, code := range rankProblemSkills(catalog.Codes, catalog.Progress) {
			label := "Плохо с практикой"
			if catalog.Progress[code].Status == "not_understood" {
				label = "Не понял тему"
			}
			data.Problems = append(data.Problems, analyticsProblem{Code: code, Name: catalog.Skills[code].Name, Label: label})
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, data); err != nil {
			log.Println("Ошибка отображения профиля:", err)
		}
	}
}
