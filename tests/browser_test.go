package tests

import (
	"crypto/rand"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"
)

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

func registerProgressUser(t *testing.T, address, email string) accountTestBrowser {
	t.Helper()
	return newAccountTestBrowser(t, address).register(email)
}

func (b accountTestBrowser) register(email string) accountTestBrowser {
	b.t.Helper()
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
