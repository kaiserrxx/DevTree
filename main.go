package main

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal("Ошибка настройки PostgreSQL: ", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL: ", err)
	}
	if err := migrate(ctx, db); err != nil {
		log.Fatal("Ошибка подготовки базы данных: ", err)
	}
	log.Println("PostgreSQL подключён")

	index := template.Must(template.ParseFiles("templates/index.html", "templates/site_nav.html"))
	analytics := template.Must(template.ParseFiles("templates/analytics.html", "templates/site_nav.html"))

	lessons, err := loadLessons()
	if err != nil {
		log.Fatal("Ошибка загрузки уроков: ", err)
	}
	study := studyPages{
		loadCatalog: func(ctx context.Context) (analyticsCatalog, error) {
			return loadAnalyticsCatalog(ctx, db)
		},
		lessons:   lessons,
		treePage:  template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
		learnPage: template.Must(template.ParseFiles("templates/learning.html", "templates/site_nav.html")),
	}
	logoutPage := template.Must(template.ParseFiles("templates/logout_confirmation.html"))

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	accounts := &accountHandlers{
		db:   db,
		page: template.Must(template.ParseFiles("templates/account.html")),
	}
	accounts.mount(mux)
	trackPage := template.Must(template.ParseFiles("templates/choose_track.html"))
	mux.HandleFunc("GET /learning-track", accounts.requireLogin(accounts.chooseTrack(trackPage)))
	mux.HandleFunc("POST /learning-track", accounts.requireLogin(accounts.saveTrack))
	profilePage := template.Must(template.ParseFiles("templates/account_profile.html", "templates/site_nav.html"))
	mux.HandleFunc("GET /profile", accounts.requireLogin(accounts.profilePage(profilePage)))
	// Остальные методы оставляют поддержку старых форм на главной.
	mux.HandleFunc("/{$}", accounts.requireLogin(indexHandler(db, index)))
	mux.HandleFunc("GET /{$}", accounts.requireLogin(study.tree))
	mux.HandleFunc("GET /learn", accounts.requireLogin(study.learn))
	mux.HandleFunc("GET /learn/{skill}", accounts.requireLogin(study.learn))
	mux.HandleFunc("GET /logout", accounts.requireLogin(logoutConfirmation(logoutPage)))
	mux.HandleFunc("/progress", accounts.requireLogin(progressHandler(db)))
	mux.HandleFunc("GET /analytics", accounts.requireLogin(analyticsHandler(analytics, func(ctx context.Context) (analyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	})))

	handler := http.NewCrossOriginProtection().Handler(mux)
	log.Println("DevTree запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
