package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"devtree/internal/app"
)

// Передаём запрос прямо обработчику, без TCP и запуска сервера.
type localSite struct{ http.Handler }

func (site localSite) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	response := httptest.NewRecorder()
	site.ServeHTTP(response, req)
	result := response.Result()
	result.Request = req
	return result, nil
}

func (site localSite) browser(t *testing.T) accountTestBrowser {
	t.Helper()
	b := newAccountTestBrowser(t, "http://devtree.test")
	b.client.Transport = site
	return b
}

func memorySite() (localSite, *memoryDB) {
	db := newMemoryDB()
	return localSite{app.NewHandler(db)}, db
}

func TestFormsWithoutDB(t *testing.T) {
	site, db := memorySite()
	b := site.browser(t)
	for _, tc := range []struct{ name, email, password, message string }{
		{"  ", "a@example.test", "valid!", "Введи имя"},
		{strings.Repeat("Я", 81), "a@example.test", "valid!", "Введи имя"},
		{"Имя", "a@", "valid!", "Проверь адрес почты"},
		{"Имя", "a@example.test", "1234!", "Пароль должен"},
		{"Имя", "a@example.test", "abcdef", "Пароль должен"},
		{"Имя", "a@example.test", strings.Repeat("я", 128) + "!", "Пароль должен"},
	} {
		page := b.request("/register", url.Values{"name": {tc.name}, "email": {tc.email}, "password": {tc.password}}, 400, "")
		requirePageText(t, page, tc.message)
	}
	if len(db.users) != 0 || len(db.sessions) != 0 {
		t.Fatal("неверная форма создала аккаунт или сеанс")
	}
}

func TestAccountWithoutDB(t *testing.T) {
	site, db := memorySite()
	email := newTestEmail()
	b := site.browser(t)
	for _, path := range []string{"/", "/profile", "/analytics", "/learn", "/learning-track"} {
		b.request(path, nil, 303, "/register")
	}
	b.request("/progress", url.Values{"skill_code": {"go"}, "status": {"studied"}}, 303, "/register")
	if db.writes != 0 {
		t.Fatal("гостю разрешена запись")
	}
	b = site.browser(t).register(email)
	b.saveStatus("terminal", "studied")
	b.checkProgress("1 из 3")
	b.request("/logout", url.Values{}, 303, "/login")
	b.request("/profile", nil, 303, "/register")
	b = site.browser(t)
	form := url.Values{"name": {"Другой"}, "email": {" " + strings.ToUpper(email) + " "}, "password": {"wrong!"}}
	requirePageText(t, b.request("/register", form, 409, ""), "Аккаунт с этой почтой уже есть")
	requirePageText(t, b.request("/login", form, 401, ""), "Проверь почту и пароль")
	if len(db.users) != 1 || len(db.sessions) != 0 {
		t.Fatal("после отказа появился дубль или сеанс")
	}
	form.Set("password", "progress!")
	b.request("/login", form, 303, "/")
	requirePageText(t, b.page("/profile"), email, "Проверка прогресса")
	requirePageText(t, b.page("/?skill=terminal"), `value="studied" selected`)
	b.checkProgress("1 из 3")
}

func TestIsolationWithoutDB(t *testing.T) {
	site, _ := memorySite()
	a := site.browser(t).register(newTestEmail())
	b := site.browser(t).register(newTestEmail())
	a.saveStatus("terminal", "studied")
	b.request("/learning-track", url.Values{"track": {"python-backend"}}, 303, "/")
	b.saveStatus("terminal", "needs_practice")
	requirePageText(t, a.page("/profile"), "Go Backend", "1 из 3")
	requirePageText(t, b.page("/profile"), "Python Backend", "0 из 3")
	requirePageText(t, b.page("/analytics"), "Терминал и Linux — Плохо с практикой")
	requirePageText(t, a.page("/analytics"), "Пока нет навыков с отметками о трудностях.")
	b.saveStatus("terminal", "started")
	requirePageText(t, b.page("/analytics"), "Пока нет навыков с отметками о трудностях.")
}

func TestProgressValidationWithoutDB(t *testing.T) {
	site, db := memorySite()
	b := site.browser(t).register(newTestEmail())
	b.saveStatus("go", "studied")
	for _, tc := range []struct {
		code, status string
		want         int
	}{
		{"", "studied", 400}, {"go", "", 400}, {"go", "other", 400}, {"missing", "studied", 404},
	} {
		b.request("/progress", url.Values{"skill_code": {tc.code}, "status": {tc.status}}, tc.want, "")
	}
	if db.writes != 2 {
		t.Fatalf("ожидались только сохранение и поиск неизвестного навыка, обращений %d", db.writes)
	}
	requirePageText(t, b.page("/?skill=go"), `value="studied" selected`)
	b.request("/progress", nil, http.StatusMethodNotAllowed, "")
}

func TestFreeStudyWithoutDB(t *testing.T) {
	site, _ := memorySite()
	b := site.browser(t).register(newTestEmail())
	requirePageText(t, b.page("/?skill=python&all=1"), "Показать мой маршрут", "0 из 5", `href="/learn/python"`, "skill=terminal&amp;all=1#skill-detail")
	requirePageText(t, b.page("/learn/python"), "Основы Python", "Самопроверка")
	requirePageText(t, b.page("/"), "Go Backend", "0 из 3")
	b.request("/learning-track", url.Values{"track": {"unknown"}}, 400, "")
	requirePageText(t, b.page("/profile"), "Go Backend")
	b.request("/learning-track", url.Values{"track": {"self"}}, 303, "/")
	b.checkProgress("0 из 5")
	requirePageText(t, b.page("/analytics"), "При самостоятельном обучении обязательной цели нет")
}

func TestCompleteRouteWithoutDB(t *testing.T) {
	site, _ := memorySite()
	b := site.browser(t).register(newTestEmail())
	b.saveStatus("terminal", "studied")
	page := b.page("/analytics")
	requirePageText(t, page, "<li>Go</li>", "<li>Деплой</li>")
	if strings.Contains(page, "<li>Терминал и Linux</li>") {
		t.Fatal("изученный шаг остался в плане")
	}
	b.saveStatus("go", "studied")
	b.saveStatus("deploy", "studied")
	b.checkProgress("3 из 3")
	requirePageText(t, b.page("/"), "Цель достигнута", `value="100"`)
	requirePageText(t, b.page("/analytics"), "Все навыки для этой цели уже изучены.", "Прогноз на следующие 7 дней — 0")
}

func TestFirstStudyAfterReset(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	first := now.AddDate(0, 0, -1)
	for _, tc := range []struct {
		status string
		count  int
	}{{"studied", 1}, {"not_started", 0}, {"studied", 1}} {
		progress := map[string]app.SkillProgress{"go": {Status: tc.status, FirstStudiedAt: &first}}
		got := app.SummarizeProgress([]string{"go"}, progress, now)
		if got.StudiedCount != tc.count || got.FirstToday != 0 || got.FirstLast7 != 1 {
			t.Errorf("%s: текущая отметка и история изучения посчитаны неверно: %+v", tc.status, got)
		}
	}
}
