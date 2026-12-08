package main

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type analyticsSkill struct {
	Code string
	Name string
}

type analyticsCatalog struct {
	Codes        []string
	Skills       map[string]analyticsSkill
	Dependencies []skillDependency
	Progress     map[string]skillProgress
}

type analyticsProblem struct {
	Name  string
	Label string
}

func loadAnalyticsCatalog(ctx context.Context, db *pgxpool.Pool) (analyticsCatalog, error) {
	rows, err := db.Query(ctx, `
		SELECT s.code, s.name, COALESCE(p.status, 'not_started'), p.first_studied_at,
			ARRAY(
				SELECT prerequisite.code
				FROM public.dependencies AS d
				JOIN public.skills AS prerequisite ON prerequisite.id = d.prerequisite_id
				WHERE d.skill_id = s.id
				ORDER BY prerequisite.id
			)
		FROM public.skills AS s
		LEFT JOIN public.skill_progress AS p ON p.skill_id = s.id AND p.profile_id = 'demo'
		ORDER BY s.id
	`)
	if err != nil {
		return analyticsCatalog{}, err
	}
	defer rows.Close()

	catalog := analyticsCatalog{
		Skills:   make(map[string]analyticsSkill),
		Progress: make(map[string]skillProgress),
	}
	for rows.Next() {
		var skill analyticsSkill
		var progress skillProgress
		var prerequisites []string
		if err := rows.Scan(&skill.Code, &skill.Name, &progress.Status, &progress.FirstStudiedAt, &prerequisites); err != nil {
			return analyticsCatalog{}, err
		}
		catalog.Codes = append(catalog.Codes, skill.Code)
		catalog.Skills[skill.Code] = skill
		catalog.Progress[skill.Code] = progress
		for _, code := range prerequisites {
			catalog.Dependencies = append(catalog.Dependencies, skillDependency{SkillCode: skill.Code, PrerequisiteCode: code})
		}
	}
	if err := rows.Err(); err != nil {
		return analyticsCatalog{}, err
	}
	return catalog, nil
}

func analyticsHandler(tmpl *template.Template, load func(context.Context) (analyticsCatalog, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catalog, err := load(r.Context())
		if err != nil {
			log.Println("Ошибка получения данных для аналитики:", err)
			var dbError *pgconn.PgError
			if errors.As(err, &dbError) && dbError.Code == "42P01" {
				http.Error(w, "Для аналитики нужны таблицы DevTree и миграция skill_progress.", http.StatusServiceUnavailable)
				return
			}
			http.Error(w, "Не удалось получить данные для аналитики.", http.StatusInternalServerError)
			return
		}

		target := r.URL.Query().Get("skill")
		if target == "" {
			if _, ok := catalog.Skills["rest"]; ok {
				target = "rest"
			} else if len(catalog.Codes) > 0 {
				target = catalog.Codes[0]
			}
		}

		data := struct {
			Skills     []analyticsSkill
			Target     string
			Route      []analyticsSkill
			RouteError bool
			Summary    progressSummary
			Problems   []analyticsProblem
		}{Target: target, Summary: summarizeProgress(catalog.Codes, catalog.Progress, time.Now())}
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
			route, err := buildRoadmap(target, catalog.Codes, catalog.Dependencies, statuses)
			if err != nil {
				log.Println("Ошибка построения маршрута:", err)
				data.RouteError = true
			}
			for _, code := range route {
				data.Route = append(data.Route, catalog.Skills[code])
			}
		}

		for _, code := range rankProblemSkills(catalog.Codes, catalog.Progress) {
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
