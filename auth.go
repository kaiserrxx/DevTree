package main

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type accountHandlers struct {
	db   *pgxpool.Pool
	page *template.Template

	attemptsMu    sync.Mutex
	attemptsByIP  map[string]int
	attemptsReset time.Time
}

type accountUserKey struct{}

type accountForm struct {
	Registration bool
	Name         string
	Email        string
	Error        string
}

func (a *accountHandlers) mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /register", a.showForm(true))
	mux.HandleFunc("POST /register", a.register)
	mux.HandleFunc("GET /login", a.showForm(false))
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("POST /logout", a.logout)
}

func (a *accountHandlers) requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		userID, err := a.sessionUser(r)
		if err != nil {
			accountError(w, err)
			return
		}
		if userID == 0 {
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), profileKey{}, accountProfileID(userID))
		ctx = context.WithValue(ctx, accountUserKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (a *accountHandlers) showForm(registration bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		userID, err := a.sessionUser(r)
		if err != nil {
			accountError(w, err)
			return
		}
		if userID != 0 {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		a.renderForm(w, http.StatusOK, accountForm{Registration: registration})
	}
}

func (a *accountHandlers) register(w http.ResponseWriter, r *http.Request) {
	form, password, ok := a.readForm(w, r, true)
	if !ok {
		return
	}
	switch {
	case form.Name == "" || !utf8.ValidString(form.Name) ||
		utf8.RuneCountInString(form.Name) > 80 || strings.ContainsRune(form.Name, 0):
		form.Error = "Введи имя длиной до 80 символов."
	case !validEmail(form.Email):
		form.Error = "Проверь адрес почты."
	case !validNewPassword(password):
		form.Error = "Пароль должен содержать от 6 до 128 символов и хотя бы один спецсимвол."
	}
	if form.Error != "" {
		a.renderForm(w, http.StatusBadRequest, form)
		return
	}

	token, err := a.createAccount(r.Context(), form.Name, form.Email, password, browserProfileID(r))
	if errors.Is(err, pgx.ErrNoRows) {
		form.Error = "Аккаунт с этой почтой уже есть. Попробуй войти."
		a.renderForm(w, http.StatusConflict, form)
		return
	}
	if err != nil {
		accountError(w, err)
		return
	}
	setSessionCookie(w, r, token)
	http.Redirect(w, r, "/learning-track", http.StatusSeeOther)
}

func (a *accountHandlers) login(w http.ResponseWriter, r *http.Request) {
	form, password, ok := a.readForm(w, r, false)
	if !ok {
		return
	}
	if !validEmail(form.Email) || !validPassword(password) {
		form.Error = "Проверь почту и пароль."
		a.renderForm(w, http.StatusUnauthorized, form)
		return
	}

	token, err := a.signIn(r.Context(), form.Email, password)
	if errors.Is(err, errInvalidCredentials) {
		form.Error = "Проверь почту и пароль."
		a.renderForm(w, http.StatusUnauthorized, form)
		return
	}
	if err != nil {
		accountError(w, err)
		return
	}
	setSessionCookie(w, r, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *accountHandlers) logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if digest := sessionHash(r); digest != nil {
		if _, err := a.db.Exec(r.Context(), "DELETE FROM public.user_sessions WHERE token_hash = $1", digest); err != nil {
			accountError(w, err)
			return
		}
	}
	setSessionCookie(w, r, "")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *accountHandlers) readForm(w http.ResponseWriter, r *http.Request, registration bool) (accountForm, string, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	form := accountForm{Registration: registration}
	if !a.allowAttempt(r.RemoteAddr) {
		form.Error = "Слишком много попыток. Попробуй через минуту."
		w.Header().Set("Retry-After", "60")
		a.renderForm(w, http.StatusTooManyRequests, form)
		return form, "", false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	if err := r.ParseForm(); err != nil {
		form.Error = "Не удалось прочитать форму. Попробуй снова."
		a.renderForm(w, http.StatusBadRequest, form)
		return form, "", false
	}
	form.Name = strings.TrimSpace(r.PostForm.Get("name"))
	form.Email = strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	return form, r.PostForm.Get("password"), true
}

func (a *accountHandlers) allowAttempt(remoteAddr string) bool {
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		ip = remoteAddr
	}
	a.attemptsMu.Lock()
	defer a.attemptsMu.Unlock()

	now := time.Now()
	if !now.Before(a.attemptsReset) {
		a.attemptsByIP = make(map[string]int)
		a.attemptsReset = now.Add(time.Minute)
	}
	if a.attemptsByIP[ip] >= 12 {
		return false
	}
	a.attemptsByIP[ip]++
	return true
}

func (a *accountHandlers) renderForm(w http.ResponseWriter, status int, form accountForm) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := a.page.Execute(w, form); err != nil {
		log.Println("Ошибка отображения формы аккаунта:", err)
	}
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return len(email) <= 254 && err == nil && address.Address == email
}

func validPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	return utf8.ValidString(password) && length >= 6 && length <= 128
}

func validNewPassword(password string) bool {
	if !validPassword(password) {
		return false
	}
	for _, char := range password {
		if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			return true
		}
	}
	return false
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	maxAge := int(sessionLifetime.Seconds())
	if token == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func accountError(w http.ResponseWriter, err error) {
	log.Println("Ошибка аккаунта:", err)
	http.Error(w, "Не удалось выполнить действие. Попробуй ещё раз.", http.StatusInternalServerError)
}
