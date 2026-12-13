//go:build integration

package tests

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func registerProgressUser(t *testing.T, address, email string) accountTestBrowser {
	t.Helper()
	b := newAccountTestBrowser(t, address)
	b.request("/register", url.Values{
		"name": {"Проверка прогресса"}, "email": {email}, "password": {"progress!"},
	}, http.StatusSeeOther, "/learning-track")
	b.request("/learning-track", url.Values{"track": {"go-backend"}}, http.StatusSeeOther, "/")
	return b
}

func (b accountTestBrowser) saveStatus(code, status string) {
	b.t.Helper()
	b.request("/progress", url.Values{"skill_code": {code}, "status": {status}},
		http.StatusSeeOther, "/?skill="+code)
}

func TestInvalidProgressDoesNotChangeData(t *testing.T) {
	address, db := startAccountTestServer(t)
	email, otherEmail := newTestEmail(), newTestEmail()
	b := registerProgressUser(t, address, email)
	other := registerProgressUser(t, address, otherEmail)
	b.saveStatus("terminal", "started")
	other.saveStatus("terminal", "needs_practice")

	for _, test := range []struct {
		code, status string
		want         int
	}{
		{"terminal", "invalid", http.StatusBadRequest},
		{"", "studied", http.StatusBadRequest},
		{"missing-skill", "studied", http.StatusNotFound},
	} {
		b.request("/progress", url.Values{"skill_code": {test.code}, "status": {test.status}}, test.want, "")
	}

	for user, want := range map[string]string{email: "started", otherEmail: "needs_practice"} {
		var count, unchanged int
		err := db.QueryRow(t.Context(), `
			SELECT count(*), count(*) FILTER (WHERE s.code = 'terminal' AND p.status = $2 AND p.first_studied_at IS NULL)
			FROM users u JOIN skill_progress p ON p.profile_id = 'user:' || u.id
			JOIN skills s ON s.id = p.skill_id WHERE u.email = $1`, user, want).Scan(&count, &unchanged)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 || unchanged != 1 {
			t.Fatalf("ожидалась одна неизменённая запись со статусом %s, получено %d из %d", want, unchanged, count)
		}
	}
}

func TestFirstStudyDateSurvivesReset(t *testing.T) {
	address, db := startAccountTestServer(t)
	email := newTestEmail()
	b := registerProgressUser(t, address, email)
	readDate := func(want string) *time.Time {
		t.Helper()
		var status string
		var date *time.Time
		err := db.QueryRow(t.Context(), `
			SELECT p.status, p.first_studied_at FROM skill_progress p
			JOIN users u ON p.profile_id = 'user:' || u.id
			JOIN skills s ON s.id = p.skill_id
			WHERE u.email = $1 AND s.code = 'terminal'`, email).Scan(&status, &date)
		if err != nil {
			t.Fatal(err)
		}
		if status != want {
			t.Fatalf("статус %s, ожидался %s", status, want)
		}
		return date
	}
	b.saveStatus("terminal", "started")
	if readDate("started") != nil {
		t.Fatal("дата появилась до изучения")
	}
	b.saveStatus("terminal", "studied")
	first := readDate("studied")
	if first == nil {
		t.Fatal("дата первого изучения не записана")
	}
	for _, status := range []string{"not_started", "studied"} {
		b.saveStatus("terminal", status)
		date := readDate(status)
		if date == nil || !date.Equal(*first) {
			t.Fatalf("после %s дата изменилась с %v на %v", status, first, date)
		}
	}
}

func TestCompletedGoBackend(t *testing.T) {
	address, _ := startAccountTestServer(t)
	b := registerProgressUser(t, address, newTestEmail())
	b.saveStatus("terminal", "studied")
	page := b.request("/analytics", nil, http.StatusOK, "")
	requirePageText(t, page, "Изучено сейчас — 1 из 15", "<li>Деплой и наблюдение</li>")
	if strings.Contains(page, "<li>Терминал и Linux</li>") {
		t.Fatal("изученный шаг остался в маршруте")
	}
	for _, code := range []string{"git", "go", "http", "json", "rest", "go-errors",
		"sql", "postgresql", "transactions", "pgx", "testing", "auth", "docker"} {
		b.saveStatus(code, "studied")
	}
	tree := b.request("/", nil, http.StatusOK, "")
	requirePageText(t, tree, "14 из 15", "Следующий шаг · Деплой и наблюдение")
	b.saveStatus("deploy", "studied")
	tree = b.request("/", nil, http.StatusOK, "")
	requirePageText(t, tree, "15 из 15", "Цель достигнута", `value="100"`)
	if strings.Contains(tree, "Следующий шаг") {
		t.Fatal("после завершения осталась кнопка следующего шага")
	}
	requirePageText(t, b.request("/profile", nil, http.StatusOK, ""), "Изучено 15 из 15 (100%)")
	requirePageText(t, b.request("/analytics", nil, http.StatusOK, ""),
		"Изучено сейчас — 15 из 15", "Все навыки для этой цели уже изучены.", "Прогноз на следующие 7 дней — 0")
}
