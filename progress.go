package main

import (
	"log"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
)

const demoProfileID = "demo"

func progressHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Используйте POST", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Не удалось прочитать форму", http.StatusBadRequest)
			return
		}

		saveProgressAndRedirect(w, r, db, r.PostForm.Get("skill_code"), r.PostForm.Get("status"))
	}
}

func saveProgressAndRedirect(w http.ResponseWriter, r *http.Request, db *pgxpool.Pool, skillCode, status string) {
	if skillCode == "" {
		http.Error(w, "Укажите код навыка", http.StatusBadRequest)
		return
	}

	switch status {
	case "not_started", "started", "almost_done", "studied", "needs_practice", "not_understood":
	default:
		http.Error(w, "Неизвестный статус навыка", http.StatusBadRequest)
		return
	}

	result, err := db.Exec(r.Context(), `
		INSERT INTO public.skill_progress (profile_id, skill_id, status, first_studied_at)
		SELECT $1::text, id, $3::text,
			CASE WHEN $3::text = 'studied' THEN CURRENT_TIMESTAMP END
		FROM public.skills
		WHERE code = $2
		ON CONFLICT (profile_id, skill_id) DO UPDATE SET
			status = EXCLUDED.status,
			first_studied_at = COALESCE(skill_progress.first_studied_at, EXCLUDED.first_studied_at)
	`, demoProfileID, skillCode, status)
	if err != nil {
		log.Println("Ошибка сохранения прогресса:", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	if result.RowsAffected() == 0 {
		http.Error(w, "Навык не найден", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, "/?skill="+url.QueryEscape(skillCode), http.StatusSeeOther)
}
