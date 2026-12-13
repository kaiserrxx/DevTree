//go:build integration

package tests

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func (b accountTestBrowser) page(path string) string {
	b.t.Helper()
	return b.request(path, nil, http.StatusOK, "")
}

func (b accountTestBrowser) checkProgress(count string) {
	b.t.Helper()
	requirePageText(b.t, b.page("/"), "Изучено <strong>"+count+"</strong>")
	requirePageText(b.t, b.page("/profile"), "Изучено "+count+" (")
	requirePageText(b.t, b.page("/analytics"), "Изучено сейчас — "+count+"</p>")
}

func TestProgressAfterLogin(t *testing.T) {
	address, _ := startAccountTestServer(t)
	email := newTestEmail()
	b := registerProgressUser(t, address, email)
	b.saveStatus("terminal", "studied")
	check := func(b accountTestBrowser) {
		t.Helper()
		requirePageText(t, b.page("/?skill=terminal"), `value="studied" selected`, "1 из 15")
	}
	check(b)
	check(b) // Обновление страницы в той же сессии.
	b.request("/logout", url.Values{}, http.StatusSeeOther, "/login")
	other := newAccountTestBrowser(t, address)
	other.request("/login", url.Values{"email": {email}, "password": {"progress!"}}, http.StatusSeeOther, "/")
	check(other)
}

func TestTrackSwitchAndSelfStudy(t *testing.T) {
	address, _ := startAccountTestServer(t)
	b := registerProgressUser(t, address, newTestEmail())
	choose := func(track string) {
		t.Helper()
		b.request("/learning-track", url.Values{"track": {track}}, http.StatusSeeOther, "/")
	}
	b.saveStatus("terminal", "studied")
	b.saveStatus("go", "studied")
	b.checkProgress("2 из 15")
	choose("python-backend")
	b.checkProgress("1 из 11")
	requirePageText(t, b.page("/profile"), "Python Backend", "1 из 11 (9%)")
	requirePageText(t, b.page("/?skill=terminal"), `value="studied" selected`)
	choose("self")
	b.checkProgress("2 из 24")
	tree := b.page("/")
	requirePageText(t, tree, "Самостоятельное обучение", "Основы Python", "skill=go#")
	if strings.Contains(tree, "Следующий шаг") || strings.Contains(tree, "Маршрут до цели") {
		t.Fatal("в самостоятельном режиме появилась обязательная цель")
	}
	requirePageText(t, b.page("/analytics"), "Статистика всех навыков", "При самостоятельном обучении обязательной цели нет")
	choose("go-backend")
	b.checkProgress("2 из 15")
	requirePageText(t, b.page("/?skill=go"), `value="studied" selected`)
}

func TestAllSkillsKeepsTrack(t *testing.T) {
	address, _ := startAccountTestServer(t)
	b := registerProgressUser(t, address, newTestEmail())
	tree := b.page("/")
	requirePageText(t, tree, "Go Backend", "0 из 15")
	if strings.Contains(tree, "Основы Python") {
		t.Fatal("лишний навык в Go Backend")
	}
	route := b.page("/analytics")
	previous := -1
	for _, name := range []string{"Терминал и Linux", "Git и GitHub", "Docker и Compose", "Деплой и наблюдение"} {
		pos := strings.Index(route, "<li>"+name+"</li>")
		if pos <= previous {
			t.Fatalf("нет шага или нарушен порядок у %s", name)
		}
		previous = pos
	}
	page := b.page("/?skill=python&all=1")
	requirePageText(t, page, "Показать мой маршрут", "0 из 24", `href="/learn/python"`, "<h3>Предпосылки</h3>", "skill=terminal&amp;all=1#skill-detail")
	requirePageText(t, b.page("/learn/python"), "Основы Python", "Самопроверка")
	requirePageText(t, b.page("/profile"), "Go Backend", "0 из 15")
	requirePageText(t, b.page("/"), "Go Backend", "0 из 15")
}

func TestProblemSkills(t *testing.T) {
	address, _ := startAccountTestServer(t)
	b := registerProgressUser(t, address, newTestEmail())
	b.saveStatus("git", "needs_practice")
	b.saveStatus("http", "not_understood")
	requirePageText(t, b.page("/analytics"), "<li>Git и GitHub — Плохо с практикой</li>", "<li>HTTP — Не понял тему</li>")
	b.saveStatus("git", "studied")
	b.saveStatus("http", "started")
	requirePageText(t, b.page("/analytics"), "Пока нет навыков с отметками о трудностях.")
	b.checkProgress("1 из 15")
}
