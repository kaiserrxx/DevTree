package app

import (
	"bytes"
	"context"
	lessondata "devtree/lessons"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"
	"sort"
	"strings"
)

type lesson struct {
	Order   int
	Track   string
	Intro   string
	Goals   []string
	Diagram struct {
		Caption string
		Steps   []struct {
			Title string
			Text  string
		}
	}
	Sections []struct {
		Title      string
		Paragraphs []string
	}
	Examples []struct {
		Title    string
		Language string
		Code     []string
		Explain  string
	}
	Practice struct {
		Task  string
		Steps []string
		Check string
		Hint  string
	}
	Review []struct {
		Question string
		Answer   string
	}
	Reading []struct {
		Label string
		URL   string
	}
}

func LoadLessons() (map[string]lesson, error) {
	files, err := lessondata.Files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	lessons := make(map[string]lesson, len(files))
	for _, file := range files {
		raw, err := lessondata.Files.ReadFile(file.Name())
		if err != nil {
			return nil, err
		}
		var content lesson
		if err := json.Unmarshal(raw, &content); err != nil {
			return nil, fmt.Errorf("урок %s: %w", file.Name(), err)
		}
		code := strings.TrimSuffix(file.Name(), ".json")
		lessons[code] = content
	}
	return lessons, nil
}

type StudyPages struct {
	LoadCatalog func(context.Context) (AnalyticsCatalog, error)
	Lessons     map[string]lesson
	TreePage    *template.Template
	LearnPage   *template.Template
}

type StudyNode struct {
	AnalyticsSkill
	Status        string
	StatusLabel   string
	HasLesson     bool
	Selected      bool
	Required      bool
	Prerequisites []AnalyticsSkill
}

type StudyGroup struct {
	Title string
	Nodes []*StudyNode
}

type studyView struct {
	Track      careerTrack
	Remaining  []AnalyticsSkill
	Map        skillMapView
	CompactMap skillMapView
	ShowAll    bool
	Groups     []StudyGroup
	Skill      *StudyNode
	Lesson     *lesson
	Completed  int
	Total      int
	Percent    int
}

var studyStatusLabels = map[string]string{
	"not_started":    "Не начато",
	"started":        "Начал изучать",
	"almost_done":    "Почти изучено",
	"studied":        "Изучено",
	"needs_practice": "Плохо с практикой",
	"not_understood": "Не понял тему",
}

func (p StudyPages) view(catalog AnalyticsCatalog, selected string, lessonsOnly bool) studyView {
	data := studyView{}
	nodes := make(map[string]*StudyNode, len(catalog.Codes))
	codes := append([]string(nil), catalog.Codes...)
	sort.SliceStable(codes, func(i, j int) bool {
		left, right := p.Lessons[codes[i]].Order, p.Lessons[codes[j]].Order
		if left == 0 {
			return false
		}
		return right == 0 || left < right
	})

	for _, code := range codes {
		content, hasLesson := p.Lessons[code]
		if lessonsOnly && !hasLesson {
			continue
		}
		status := catalog.Progress[code].Status
		if status == "" {
			status = "not_started"
		}
		node := &StudyNode{
			AnalyticsSkill: catalog.Skills[code],
			Status:         status,
			StatusLabel:    studyStatusLabels[status],
			HasLesson:      hasLesson,
			Selected:       code == selected,
		}
		nodes[code] = node
		if status == "studied" {
			data.Completed++
		}
		data.Total++
		track := content.Track
		if !hasLesson {
			track = "Другие навыки"
		}
		last := len(data.Groups) - 1
		if last < 0 || data.Groups[last].Title != track {
			data.Groups = append(data.Groups, StudyGroup{Title: track})
			last++
		}
		data.Groups[last].Nodes = append(data.Groups[last].Nodes, node)
	}

	for _, dependency := range catalog.Dependencies {
		node := nodes[dependency.SkillCode]
		prerequisite, known := catalog.Skills[dependency.PrerequisiteCode]
		if node != nil && known {
			node.Prerequisites = append(node.Prerequisites, prerequisite)
		}
		if required := nodes[dependency.PrerequisiteCode]; dependency.SkillCode == selected && required != nil {
			required.Required = true
		}
	}
	if data.Total > 0 {
		data.Percent = 100 * data.Completed / data.Total
	}
	data.Skill = nodes[selected]
	if content, ok := p.Lessons[selected]; data.Skill != nil && ok {
		data.Lesson = &content
	}
	return data
}

func (p StudyPages) Tree(w http.ResponseWriter, r *http.Request) {
	catalog, err := p.LoadCatalog(r.Context())
	if err != nil {
		log.Println("Ошибка загрузки дерева:", err)
		http.Error(w, "Не удалось загрузить дерево навыков.", http.StatusInternalServerError)
		return
	}
	if catalog.Track == "" {
		if _, signedIn := r.Context().Value(accountUserKey{}).(int64); signedIn {
			http.Redirect(w, r, "/learning-track", http.StatusSeeOther)
			return
		}
	}
	selected := r.URL.Query().Get("skill")
	track := findCareerTrack(catalog.Track)
	showAll := r.URL.Query().Get("all") == "1"
	var remaining []AnalyticsSkill
	if track.Goal != "" {
		codes, err := RouteSkillCodes(catalog)
		if err != nil {
			log.Println("Ошибка построения маршрута:", err)
			http.Error(w, "Не удалось построить маршрут.", http.StatusInternalServerError)
			return
		}
		for _, code := range codes {
			if catalog.Progress[code].Status != "studied" {
				remaining = append(remaining, catalog.Skills[code])
			}
		}
		if selected != "" && !slices.Contains(codes, selected) {
			showAll = true
		}
		if !showAll {
			catalog.Codes = codes
		}
	}
	data := p.view(catalog, selected, false)
	data.Track = track
	data.Remaining = remaining
	data.ShowAll = showAll
	goalName := track.Name
	if showAll || track.Goal == "" {
		goalName = ""
	}
	data.Map = skillMapView{Rows: BuildSkillMap(data.Groups, goalName, 4), ShowAll: showAll}
	data.CompactMap = skillMapView{Rows: BuildSkillMap(data.Groups, goalName, 2), ShowAll: showAll}
	if selected != "" && data.Skill == nil {
		http.NotFound(w, r)
		return
	}
	renderStudyPage(w, p.TreePage, data)
}

func (p StudyPages) Learn(w http.ResponseWriter, r *http.Request) {
	catalog, err := p.LoadCatalog(r.Context())
	if err != nil {
		log.Println("Ошибка загрузки курса:", err)
		http.Error(w, "Не удалось загрузить курс.", http.StatusInternalServerError)
		return
	}
	code := r.PathValue("skill")
	data := p.view(catalog, code, true)
	if code != "" && data.Lesson == nil {
		http.NotFound(w, r)
		return
	}
	renderStudyPage(w, p.LearnPage, data)
}

func renderStudyPage(w http.ResponseWriter, page *template.Template, data any) {
	var body bytes.Buffer
	if err := page.Execute(&body, data); err != nil {
		log.Println("Ошибка отображения страницы:", err)
		http.Error(w, "Не удалось отобразить страницу.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = body.WriteTo(w)
}

func LogoutConfirmation(page *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		back := "/"
		switch r.URL.Query().Get("from") {
		case "analytics":
			back = "/analytics"
		case "profile":
			back = "/profile"
		case "learn":
			back = "/learn"
		}
		renderStudyPage(w, page, back)
	}
}
