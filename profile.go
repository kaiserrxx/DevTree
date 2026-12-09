package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

const profileCookie = "devtree_profile"

type profileKey struct{}

func profileID(ctx context.Context) string {
	id, _ := ctx.Value(profileKey{}).(string)
	return id
}

func browserProfile(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/progress" && r.URL.Path != "/analytics" {
			next.ServeHTTP(w, r)
			return
		}

		id := browserProfileID(r)
		if id == "" {
			var token [16]byte
			if _, err := rand.Read(token[:]); err != nil {
				http.Error(w, "Не удалось создать профиль", http.StatusInternalServerError)
				return
			}
			id = hex.EncodeToString(token[:])
			http.SetCookie(w, &http.Cookie{
				Name:     profileCookie,
				Value:    id,
				Path:     "/",
				MaxAge:   365 * 24 * 60 * 60,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   r.TLS != nil,
			})
		}
		w.Header().Set("Cache-Control", "private, no-store")
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), profileKey{}, id)))
	})
}

func browserProfileID(r *http.Request) string {
	cookie, err := r.Cookie(profileCookie)
	if err != nil {
		return ""
	}
	decoded, err := hex.DecodeString(cookie.Value)
	if err != nil || len(decoded) != 16 {
		return ""
	}
	return hex.EncodeToString(decoded)
}
