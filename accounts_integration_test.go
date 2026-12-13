//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"html/template"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testDatabaseURL = "postgres://devtree_test:devtree_test@127.0.0.1:55432/devtree_test?sslmode=disable"

func TestRegistrationAndLogin(t *testing.T) {
	address, _ := startAccountTestServer(t)
	browser := newAccountTestBrowser(t, address)
	browser.request("/profile", nil, http.StatusSeeOther, "/register")
	page := browser.request("/register", nil, http.StatusOK, "")
	requirePageText(t, page, `action="/register"`)

	const name, password = "Тест регистрации", "trees!"
	email := newTestEmail()
	registration := url.Values{"name": {name}, "email": {email}, "password": {"trees1"}}
	browser.request("/register", registration, http.StatusBadRequest, "")
	browser.request("/profile", nil, http.StatusSeeOther, "/register")

	registration.Set("password", password)
	browser.request("/register", registration, http.StatusSeeOther, "/learning-track")
	profile := browser.request("/profile", nil, http.StatusOK, "")
	requirePageText(t, profile, name, email)

	browser.request("/logout", url.Values{}, http.StatusSeeOther, "/login")
	browser.request("/profile", nil, http.StatusSeeOther, "/register")

	// Новый браузер начинает с пустыми cookie.
	browser = newAccountTestBrowser(t, address)
	registration.Set("email", strings.ToUpper(email))
	browser.request("/register", registration, http.StatusConflict, "")
	browser.request("/profile", nil, http.StatusSeeOther, "/register")

	login := url.Values{"email": {email}, "password": {"wrong!"}}
	browser.request("/login", login, http.StatusUnauthorized, "")
	browser.request("/profile", nil, http.StatusSeeOther, "/register")

	login.Set("password", password)
	browser.request("/login", login, http.StatusSeeOther, "/")
	profile = browser.request("/profile", nil, http.StatusOK, "")
	requirePageText(t, profile, name, email)
}

func TestAccountDataIsolation(t *testing.T) {
	address, _ := startAccountTestServer(t)
	first := newAccountTestBrowser(t, address)
	second := newAccountTestBrowser(t, address)
	const firstName, secondName = "Тестовый пользователь А", "Тестовый пользователь Б"
	firstEmail, secondEmail := newTestEmail(), newTestEmail()
	first.request("/register", url.Values{
		"name": {firstName}, "email": {firstEmail}, "password": {"first!"},
	}, http.StatusSeeOther, "/learning-track")
	second.request("/register", url.Values{
		"name": {secondName}, "email": {secondEmail}, "password": {"second!"},
	}, http.StatusSeeOther, "/learning-track")

	first.request("/learning-track", url.Values{"track": {"go-backend"}}, http.StatusSeeOther, "/")
	second.request("/learning-track", url.Values{"track": {"python-backend"}}, http.StatusSeeOther, "/")

	const skillPage = "/?skill=terminal"
	first.request("/progress", url.Values{
		"skill_code": {"terminal"}, "status": {"studied"},
	}, http.StatusSeeOther, skillPage)
	secondProfile := second.request("/profile", nil, http.StatusOK, "")
	requirePageText(t, secondProfile, "Изучено 0 из ")
	second.request("/progress", url.Values{
		"skill_code": {"terminal"}, "status": {"needs_practice"},
	}, http.StatusSeeOther, skillPage)

	firstProfile := first.request("/profile", nil, http.StatusOK, "")
	secondProfile = second.request("/profile", nil, http.StatusOK, "")
	requirePageText(t, firstProfile, firstName, firstEmail, "Go Backend", "Изучено 1 из ")
	requirePageText(t, secondProfile, secondName, secondEmail, "Python Backend", "Изучено 0 из ", "Терминал и Linux", "Плохо с практикой")
	if strings.Contains(firstProfile, "Терминал и Linux") {
		t.Error("в первом профиле появился навык для повторения из второго профиля")
	}
	if strings.Contains(firstProfile, secondEmail) || strings.Contains(firstProfile, secondName) {
		t.Fatal("в первом профиле отображаются данные второго пользователя")
	}
	if strings.Contains(secondProfile, firstEmail) || strings.Contains(secondProfile, firstName) {
		t.Fatal("во втором профиле отображаются данные первого пользователя")
	}
}

func startAccountTestServer(t *testing.T) (string, *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, testDatabaseURL)
	if err != nil {
		t.Fatalf("настройка тестовой PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	if err := db.Ping(ctx); err != nil {
		t.Fatalf("тестовая PostgreSQL недоступна на 127.0.0.1:55432: %v", err)
	}
	if err := migrate(ctx, db); err != nil {
		t.Fatalf("миграции тестовой базы: %v", err)
	}
	accounts := &accountHandlers{
		db:   db,
		page: template.Must(template.ParseFiles("templates/account.html")),
	}
	profile := template.Must(template.ParseFiles("templates/account_profile.html", "templates/site_nav.html"))
	mux := http.NewServeMux()
	accounts.mount(mux)
	load := func(ctx context.Context) (analyticsCatalog, error) {
		return loadAnalyticsCatalog(ctx, db)
	}
	lessons, err := loadLessons()
	if err != nil {
		t.Fatal(err)
	}
	study := studyPages{
		loadCatalog: load,
		lessons:     lessons,
		treePage:    template.Must(template.ParseFiles("templates/skill_tree.html", "templates/site_nav.html")),
	}
	analytics := template.Must(template.ParseFiles("templates/analytics.html", "templates/site_nav.html"))
	mux.HandleFunc("GET /{$}", accounts.requireLogin(study.tree))
	mux.HandleFunc("GET /analytics", accounts.requireLogin(analyticsHandler(analytics, load)))
	mux.HandleFunc("GET /profile", accounts.requireLogin(accounts.profilePage(profile)))
	mux.HandleFunc("POST /progress", accounts.requireLogin(progressHandler(db)))
	mux.HandleFunc("POST /learning-track", accounts.requireLogin(accounts.saveTrack))
	server := httptest.NewServer(http.NewCrossOriginProtection().Handler(mux))
	t.Cleanup(server.Close)
	return server.URL, db
}

type accountTestBrowser struct {
	t       *testing.T
	address string
	client  *http.Client
}

func newAccountTestBrowser(t *testing.T, address string) accountTestBrowser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Jar:     jar,
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return accountTestBrowser{t: t, address: address, client: client}
}

func (b accountTestBrowser) request(path string, form url.Values, wantStatus int, wantLocation string) string {
	b.t.Helper()
	var response *http.Response
	var err error
	if form == nil {
		response, err = b.client.Get(b.address + path)
	} else {
		response, err = b.client.PostForm(b.address+path, form)
	}
	if err != nil {
		b.t.Fatalf("запрос %s: %v", path, err)
	}
	defer response.Body.Close()
	if location := response.Header.Get("Location"); response.StatusCode != wantStatus || location != wantLocation {
		b.t.Fatalf("%s %s: получен статус %d, Location %q, ожидается %d, Location %q",
			response.Request.Method, path, response.StatusCode, location, wantStatus, wantLocation)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		b.t.Fatalf("чтение ответа %s: %v", path, err)
	}
	return string(body)
}

func requirePageText(t *testing.T, page string, expected ...string) {
	t.Helper()
	for _, value := range expected {
		if !strings.Contains(page, value) {
			t.Errorf("в ответе нет %q", value)
		}
	}
}

func newTestEmail() string {
	return "devtree-" + strings.ToLower(rand.Text()) + "@example.test"
}
