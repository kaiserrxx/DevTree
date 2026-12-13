package app

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"time"
)

type AnalyticsSkill struct {
	Code        string
	Name        string
	Description string
}

type AnalyticsCatalog struct {
	Track        string
	Codes        []string
	Skills       map[string]AnalyticsSkill
	Dependencies []SkillDependency
	Progress     map[string]SkillProgress
}

type analyticsProblem struct {
	Code  string
	Name  string
	Label string
}

func AnalyticsHandler(tmpl *template.Template, load func(context.Context) (AnalyticsCatalog, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catalog, err := load(r.Context())
		if err != nil {
			log.Println("Ошибка получения данных для аналитики:", err)
			http.Error(w, "Не удалось получить данные для аналитики.", http.StatusInternalServerError)
			return
		}

		target := r.URL.Query().Get("skill")
		if target == "" {
			target = findCareerTrack(catalog.Track).Goal
		}
		routeCodes, err := RouteSkillCodes(catalog)
		if err != nil {
			log.Println("Ошибка построения маршрута для статистики:", err)
			http.Error(w, "Не удалось получить статистику маршрута.", http.StatusInternalServerError)
			return
		}

		data := struct {
			Skills     []AnalyticsSkill
			Target     string
			TrackGoal  string
			Route      []AnalyticsSkill
			RouteError bool
			Summary    ProgressSummary
			Problems   []analyticsProblem
		}{Target: target, TrackGoal: findCareerTrack(catalog.Track).Goal, Summary: SummarizeProgress(routeCodes, catalog.Progress, time.Now())}
		statuses := make(map[string]string, len(catalog.Codes))
		for _, code := range catalog.Codes {
			data.Skills = append(data.Skills, catalog.Skills[code])
			statuses[code] = catalog.Progress[code].Status
		}

		if target != "" {
			if _, ok := catalog.Skills[target]; !ok {
				http.Error(w, "Навык не найден.", http.StatusNotFound)
				return
			}
			route, err := BuildRoadmap(target, catalog.Codes, catalog.Dependencies, statuses)
			if err != nil {
				log.Println("Ошибка построения маршрута:", err)
				data.RouteError = true
			}
			for _, code := range route {
				data.Route = append(data.Route, catalog.Skills[code])
			}
		}

		for _, code := range RankProblemSkills(catalog.Codes, catalog.Progress) {
			label := "Плохо с практикой"
			if statuses[code] == "not_understood" {
				label = "Не понял тему"
			}
			data.Problems = append(data.Problems, analyticsProblem{Name: catalog.Skills[code].Name, Label: label})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			log.Println("Ошибка отображения аналитики:", err)
		}
	}
}
