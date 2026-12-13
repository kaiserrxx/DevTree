package tests

import (
	"devtree/internal/app"

	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBrowserProfiles(t *testing.T) {
	handler := app.BrowserProfile(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(app.ProfileID(r.Context())))
	}))
	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest("GET", "/", nil))
	cookies := first.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != app.ProfileCookie || !cookies[0].HttpOnly || len(first.Body.String()) != 32 {
		t.Fatal("Не создан cookie профиля")
	}
	for _, path := range []string{"/", "/analytics", "/progress"} {
		req := httptest.NewRequest("GET", path, nil)
		req.AddCookie(cookies[0])
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Body.String() != first.Body.String() || len(response.Result().Cookies()) != 0 {
			t.Fatalf("Профиль изменился на %s", path)
		}
	}
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest("GET", "/", nil))
	if second.Body.String() == first.Body.String() {
		t.Fatal("Два браузера получили одинаковый профиль")
	}
}

func TestInvalidProfileCookie(t *testing.T) {
	handler := app.BrowserProfile(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(app.ProfileID(r.Context())))
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: app.ProfileCookie, Value: "demo"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if len(response.Body.String()) != 32 || len(response.Result().Cookies()) != 1 {
		t.Fatal("Некорректный cookie не был заменён")
	}
}
