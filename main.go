package main

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	mux := http.NewServeMux()
	ctx := context.Background()

	db, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal("Ошибка настройки PostgreSQL: ", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL: ", err)
	}

	log.Println("PostgreSQL успешно подключён!")

	var count int

	err = db.QueryRow(ctx, "SELECT COUNT(*) FROM skills").Scan(&count)
	if err != nil {
		log.Fatal("Ошибка получения навыков: ", err)
	}

	log.Println("Количество навыков в базе:", count)
	rows, err := db.Query(ctx, "SELECT code, name, description FROM skills ORDER BY id")
	if err != nil {
		log.Fatal("Ошибка получения списка навыков: ", err)
	}

	for rows.Next() {
		var code, name, description string

		err := rows.Scan(&code, &name, &description)
		if err != nil {
			log.Fatal("Ошибка чтения навыка: ", err)
		}

		log.Println(code, "-", name, "-", description)
	}

	queryErr := rows.Err()
	rows.Close()

	if queryErr != nil {
		log.Fatal("Ошибка чтения строк: ", queryErr)
	}

	// Подключаем CSS
	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))
	analyticsTemplate := template.Must(template.ParseFiles("templates/analytics.html"))
	mux.HandleFunc("GET /analytics", analyticsHandler(analyticsTemplate, func(ctx context.Context) (analyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	}))

	// Загружаем HTML-шаблон
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	mux.HandleFunc("/progress", progressHandler(db))

	// Обрабатываем главную страницу
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		description := "Нажми на навык, чтобы узнать о нём больше."

		// Получаем название выбранного навыка
		skill := r.URL.Query().Get("skill")

		if r.Method == http.MethodPost {
			var status string

			switch r.FormValue("action") {
			case "add":
				status = "studied"
			case "remove":
				status = "not_started"
			default:
				http.Error(w, "Неизвестное действие", http.StatusBadRequest)
				return
			}

			saveProgressAndRedirect(w, r, db, skill, status)
			return
		}

		studiedSkills := make(map[string]bool)
		skillStatuses := make(map[string]string)

		rows, err := db.Query(
			r.Context(),
			`SELECT s.code, p.status
			 FROM public.skill_progress p
			 JOIN public.skills s ON p.skill_id = s.id
			 WHERE p.profile_id = $1`,
			demoProfileID,
		)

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
				http.Error(w, "Ошибка чтения данных", http.StatusInternalServerError)
				return
			}

			skillStatuses[code] = status
			studiedSkills[code] = status == "studied"
		}

		if err := rows.Err(); err != nil {
			log.Println("Ошибка чтения строк:", err)
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}

		isStudied := studiedSkills[skill]
		selectedStatus := skillStatuses[skill]
		if selectedStatus == "" {
			selectedStatus = "not_started"
		}
		completed := 0

		for _, name := range []string{"go", "http", "sql", "rest", "postgresql"} {
			if studiedSkills[name] {
				completed++
			}
		}

		percent := completed * 100 / 5

		if skill != "" {
			err := db.QueryRow(
				r.Context(),
				"SELECT description FROM skills WHERE code = $1",
				skill,
			).Scan(&description)

			if err != nil {
				log.Println("Ошибка получения описания:", err)
				description = "Не удалось найти описание навыка."
			}
		}

		// Передаём описание в HTML

		data := struct {
			Description   string
			SkillCode     string
			Status        string
			SkillStatuses map[string]string
			Studied       bool
			StudiedSkills map[string]bool
			Completed     int
			Percent       int
			Selected      bool
		}{
			Description:   description,
			SkillCode:     skill,
			Status:        selectedStatus,
			SkillStatuses: skillStatuses,
			Studied:       isStudied,
			StudiedSkills: studiedSkills,
			Completed:     completed,
			Percent:       percent,
			Selected:      skill != "",
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Println(err)
		}
	})

	log.Println("DevTree запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
