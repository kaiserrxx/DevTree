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

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	accounts := &accountHandlers{
		db:   db,
		page: template.Must(template.ParseFiles("templates/account.html")),
	}
	accounts.mount(mux)
	profilePage := template.Must(template.ParseFiles("templates/account_profile.html", "templates/site_nav.html"))
	mux.HandleFunc("GET /profile", accounts.requireLogin(accounts.profilePage(profilePage)))
	mux.HandleFunc("/{$}", accounts.requireLogin(indexHandler(db, index)))
	mux.HandleFunc("/progress", accounts.requireLogin(progressHandler(db)))
	mux.HandleFunc("GET /analytics", accounts.requireLogin(analyticsHandler(analytics, func(ctx context.Context) (analyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	})))

	handler := http.NewCrossOriginProtection().Handler(mux)
	log.Println("DevTree запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
