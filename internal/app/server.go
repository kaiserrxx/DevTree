package app

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Database содержит только операции, нужные обработчикам.
// На сайте их выполняет pgxpool.Pool, в модульных тестах — хранилище в памяти.
type Database interface {
	Begin(context.Context) (pgx.Tx, error)
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func NewHandler(db Database) http.Handler {
	index := template.Must(template.ParseFiles("templates/index.html", "templates/site_nav.html"))
	analytics := template.Must(template.ParseFiles("templates/analytics.html", "templates/site_nav.html"))

	lessons, err := LoadLessons()
	if err != nil {
		log.Fatal("Ошибка загрузки уроков: ", err)
	}
	study := StudyPages{
		LoadCatalog: func(ctx context.Context) (AnalyticsCatalog, error) {
			return loadAnalyticsCatalog(ctx, db)
		},
		Lessons:   lessons,
		TreePage:  template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
		LearnPage: template.Must(template.ParseFiles("templates/learning.html", "templates/site_nav.html")),
	}
	logoutPage := template.Must(template.ParseFiles("templates/logout_confirmation.html", "templates/site_nav.html"))

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	accounts := &accountHandlers{
		db:   db,
		page: template.Must(template.ParseFiles("templates/account.html", "templates/site_nav.html")),
	}
	accounts.mount(mux)
	trackPage := template.Must(template.ParseFiles("templates/choose_track.html", "templates/site_nav.html"))
	mux.HandleFunc("GET /learning-track", accounts.requireLogin(accounts.chooseTrack(trackPage)))
	mux.HandleFunc("POST /learning-track", accounts.requireLogin(accounts.saveTrack))
	profilePage := template.Must(template.ParseFiles("templates/account_profile.html", "templates/site_nav.html"))
	mux.HandleFunc("GET /profile", accounts.requireLogin(accounts.profilePage(profilePage)))
	// Остальные методы оставляют поддержку старых форм на главной.
	mux.HandleFunc("/{$}", accounts.requireLogin(indexHandler(db, index)))
	mux.HandleFunc("GET /{$}", accounts.requireLogin(study.Tree))
	mux.HandleFunc("GET /learn", accounts.requireLogin(study.Learn))
	mux.HandleFunc("GET /learn/{skill}", accounts.requireLogin(study.Learn))
	mux.HandleFunc("GET /logout", accounts.requireLogin(LogoutConfirmation(logoutPage)))
	mux.HandleFunc("/progress", accounts.requireLogin(progressHandler(db)))
	mux.HandleFunc("GET /analytics", accounts.requireLogin(AnalyticsHandler(analytics, func(ctx context.Context) (AnalyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	})))

	return http.NewCrossOriginProtection().Handler(mux)
}
