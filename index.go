package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type indexData struct {
	Description   string
	SkillCode     string
	Status        string
	StudiedSkills map[string]bool
	SkillStatuses map[string]string
	Completed     int
	Percent       int
	Selected      bool
}

func indexHandler(db *pgxpool.Pool, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		skill := r.URL.Query().Get("skill")

		// Старые кнопки «изучено» и «снять отметку» тоже продолжают работать.
		if r.Method == http.MethodPost {
			switch r.FormValue("action") {
			case "add":
				saveProgressAndRedirect(w, r, db, skill, "studied")
			case "remove":
				saveProgressAndRedirect(w, r, db, skill, "not_started")
			default:
				http.Error(w, "Неизвестное действие", http.StatusBadRequest)
			}
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		data := indexData{
			Description:   "Нажми на навык, чтобы узнать о нём больше.",
			SkillCode:     skill,
			Status:        "not_started",
			Selected:      skill != "",
			StudiedSkills: make(map[string]bool),
			SkillStatuses: make(map[string]string),
		}

		rows, err := db.Query(r.Context(), `
			SELECT s.code, COALESCE(p.status, 'not_started')
			FROM public.skills s
			LEFT JOIN public.skill_progress p
				ON p.skill_id = s.id AND p.profile_id = $1
		`, profileID(r.Context()))
		if err != nil {
			log.Println("Ошибка получения прогресса:", err)
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var code, status string
			if err := rows.Scan(&code, &status); err != nil {
				log.Println("Ошибка чтения прогресса:", err)
				http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
				return
			}

			data.StudiedSkills[code] = status == "studied"
			data.SkillStatuses[code] = status

			if code == skill {
				data.Status = status
			}
		}
		if err := rows.Err(); err != nil {
			log.Println("Ошибка чтения прогресса:", err)
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}
		rows.Close()

		// SVG пока содержит только эти пять навыков.
		for _, code := range []string{"go", "http", "sql", "rest", "postgresql"} {
			if data.StudiedSkills[code] {
				data.Completed++
			}
		}
		data.Percent = data.Completed * 100 / 5

		if data.Selected {
			err := db.QueryRow(r.Context(), "SELECT description FROM public.skills WHERE code = $1", skill).Scan(&data.Description)
			if err == pgx.ErrNoRows {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				log.Println("Ошибка получения описания:", err)
				http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			log.Println("Ошибка отображения дерева:", err)
		}
	}
}