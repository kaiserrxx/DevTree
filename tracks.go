package main

import (
	"html/template"
	"net/http"
)

type careerTrack struct {
	Code, Name, Goal string
}

var careerTracks = []careerTrack{
	{"go-backend", "Go Backend", "deploy"},
	{"go-fullstack", "Go Full Stack", "go-fullstack"},
	{"python-backend", "Python Backend", "python-backend"},
	{"python-fullstack", "Python Full Stack", "python-fullstack"},
	{"self", "Изучать самостоятельно", ""},
}

func findCareerTrack(code string) careerTrack {
	for _, track := range careerTracks {
		if track.Code == code {
			return track
		}
	}
	return careerTrack{}
}

func (a *accountHandlers) chooseTrack(page *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := ctx.Value(accountUserKey{}).(int64)
		var data struct {
			Current string
			Tracks  []careerTrack
		}
		data.Tracks = careerTracks
		if err := a.db.QueryRow(ctx, "SELECT learning_track FROM public.users WHERE id = $1", userID).Scan(&data.Current); err != nil {
			accountError(w, err)
			return
		}
		renderStudyPage(w, page, data)
	}
}

func (a *accountHandlers) saveTrack(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не удалось прочитать выбор.", http.StatusBadRequest)
		return
	}
	track := findCareerTrack(r.PostForm.Get("track"))
	if track.Code == "" {
		http.Error(w, "Выбери одно из направлений.", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	userID, _ := ctx.Value(accountUserKey{}).(int64)
	if _, err := a.db.Exec(ctx, "UPDATE public.users SET learning_track = $1 WHERE id = $2", track.Code, userID); err != nil {
		accountError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
