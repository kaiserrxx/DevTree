package main

import (
	"context"
	"devtree/internal/app"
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
	if err := app.Migrate(ctx, db); err != nil {
		log.Fatal("Ошибка подготовки базы данных: ", err)
	}
	log.Println("PostgreSQL подключён")

	handler := app.NewHandler(db)
	log.Println("DevTree запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
