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

	index := template.Must(template.ParseFiles("templates/index.html"))
	analytics := template.Must(template.ParseFiles("templates/analytics.html"))

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", indexHandler(db, index))
	mux.HandleFunc("/progress", progressHandler(db))
	mux.HandleFunc("GET /analytics", analyticsHandler(analytics, func(ctx context.Context) (analyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	}))

	log.Println("DevTree запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", browserProfile(mux)))
}
