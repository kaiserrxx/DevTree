package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	sessionCookie    = "devtree_session"
	sessionLifetime  = 7 * 24 * time.Hour
	passwordSaltSize = 16
)

var errInvalidCredentials = errors.New("invalid credentials")

func (a *accountHandlers) createAccount(ctx context.Context, name, email, password, browserID string) (string, error) {
	salt := make([]byte, passwordSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	passwordHash, err := hashPassword(password, salt)
	if err != nil {
		return "", err
	}

	var token string
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var userID int64
		err := tx.QueryRow(ctx, `
			INSERT INTO public.users (name, email, password_salt, password_hash)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (email) DO NOTHING
			RETURNING id
		`, name, email, salt, passwordHash).Scan(&userID)
		if err != nil {
			return err
		}

		// Привязываем старые отметки этого браузера к аккаунту.
		if browserID != "" {
			_, err := tx.Exec(ctx, `
				UPDATE public.skill_progress
				SET profile_id = $1
				WHERE profile_id = $2
			`, accountProfileID(userID), browserID)
			if err != nil {
				return err
			}
		}

		token, err = createSession(ctx, tx, userID)
		return err
	})
	return token, err
}

func (a *accountHandlers) signIn(ctx context.Context, email, password string) (string, error) {
	var userID int64
	var salt, storedHash []byte
	err := a.db.QueryRow(ctx, `
		SELECT id, password_salt, password_hash
		FROM public.users
		WHERE email = $1
	`, email).Scan(&userID, &salt, &storedHash)
	if errors.Is(err, pgx.ErrNoRows) {
		// Проверка пароля занимает одинаковую работу и для незнакомого адреса.
		salt = make([]byte, passwordSaltSize)
	} else if err != nil {
		return "", err
	}
	passwordHash, err := hashPassword(password, salt)
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare(storedHash, passwordHash) != 1 {
		return "", errInvalidCredentials
	}

	var token string
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		token, err = createSession(ctx, tx, userID)
		return err
	})
	return token, err
}

func hashPassword(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, 600_000, sha256.Size)
}

func createSession(ctx context.Context, tx pgx.Tx, userID int64) (string, error) {
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	digest := sha256.Sum256(token[:])
	if _, err := tx.Exec(ctx, "DELETE FROM public.user_sessions WHERE expires_at <= CURRENT_TIMESTAMP"); err != nil {
		return "", err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO public.user_sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, $3)
	`, digest[:], userID, time.Now().Add(sessionLifetime))
	return hex.EncodeToString(token[:]), err
}

func (a *accountHandlers) sessionUser(r *http.Request) (int64, error) {
	digest := sessionHash(r)
	if digest == nil {
		return 0, nil
	}

	var userID int64
	err := a.db.QueryRow(r.Context(), `
		SELECT user_id
		FROM public.user_sessions
		WHERE token_hash = $1 AND expires_at > CURRENT_TIMESTAMP
	`, digest).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return userID, err
}

func sessionHash(r *http.Request) []byte {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	token, err := hex.DecodeString(cookie.Value)
	if err != nil || len(token) != 32 {
		return nil
	}
	digest := sha256.Sum256(token)
	return digest[:]
}

func accountProfileID(userID int64) string {
	return "user:" + strconv.FormatInt(userID, 10)
}
