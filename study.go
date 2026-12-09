package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"
	"sort"
	"strings"
)

//go:embed lessons/*.json
var lessonFiles embed.FS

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

func loadLessons() (map[string]lesson, error) {
	files, err := lessonFiles.ReadDir("lessons")
	if err != nil {
		return nil, err
	}
	lessons := make(map[string]lesson, len(files))
	for _, file := range files {
		raw, err := lessonFiles.ReadFile("lessons/" + file.Name())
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

type studyPages struct {
	loadCatalog func(context.Context) (analyticsCatalog, error)
	lessons     map[string]lesson
	treePage    *template.Template
	learnPage   *template.Template
}

type studyNode struct {
	analyticsSkill
	Status        string
	StatusLabel   string
	HasLesson     bool
	Selected      bool
	Required      bool
	Prerequisites []analyticsSkill
}

type studyGroup struct {
	Title string
	Nodes []*studyNode
}

type studyView struct {
	Track careerTrack
	Remaining []analyticsSkill
	Levels [][]*studyNode
	ShowAll bool
	Groups    []studyGroup
	Skill     *studyNode
	Lesson    *lesson
	Completed int
	Total     int
	Percent   int
}

var studyStatusLabels = map[string]string{
	"not_started":    "Не начато",
	"started":        "Начал изучать",
	"almost_done":    "Почти изучено",
	"studied":        "Изучено",
	"needs_practice": "Плохо с практикой",
	"not_understood": "Не понял тему",
}

func (p studyPages) view(catalog analyticsCatalog, selected string, lessonsOnly bool) studyView {
	data := studyView{}
	nodes := make(map[string]*studyNode, len(catalog.Codes))
	codes := append([]string(nil), catalog.Codes...)
	sort.SliceStable(codes, func(i, j int) bool {
		left, right := p.lessons[codes[i]].Order, p.lessons[codes[j]].Order
		if left == 0 {
			return false
		}
		return right == 0 || left < right
	})

	for _, code := range codes {
		content, hasLesson := p.lessons[code]
		if lessonsOnly && !hasLesson {
			continue
		}
		status := catalog.Progress[code].Status
		if status == "" {
			status = "not_started"
		}
		node := &studyNode{
			analyticsSkill: catalog.Skills[code],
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
			data.Groups = append(data.Groups, studyGroup{Title: track})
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
	if content, ok := p.lessons[selected]; data.Skill != nil && ok {
		data.Lesson = &content
	}
	return data
}

func (p studyPages) tree(w http.ResponseWriter, r *http.Request) {
	catalog, err := p.loadCatalog(r.Context())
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
	var remaining []analyticsSkill
	if track.Goal != "" {
		codes, err := buildRoadmap(track.Goal, catalog.Codes, catalog.Dependencies, nil)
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
	data.Levels = skillLevels(data.Groups)
	if selected != "" && data.Skill == nil {
		http.NotFound(w, r)
		return
	}
	renderStudyPage(w, p.treePage, data)
}

// Размещаем зависимые навыки ниже их предпосылок.
func skillLevels(groups []studyGroup) [][]*studyNode {
	var nodes []*studyNode
	visible := make(map[string]bool)
	for _, group := range groups {
		for _, node := range group.Nodes {
			nodes = append(nodes, node)
			visible[node.Code] = true
		}
	}
	placed := make(map[string]bool)
	var levels [][]*studyNode
	for len(placed) < len(nodes) {
		var row []*studyNode
		for _, node := range nodes {
			if placed[node.Code] {
				continue
			}
			ready := true
			for _, prerequisite := range node.Prerequisites {
				if visible[prerequisite.Code] && !placed[prerequisite.Code] {
					ready = false
					break
				}
			}
			if ready {
				row = append(row, node)
			}
		}
		if len(row) == 0 {
			for _, node := range nodes {
				if !placed[node.Code] {
					row = append(row, node)
				}
			}
		}
		for _, node := range row {
			placed[node.Code] = true
		}
		levels = append(levels, row)
	}
	return levels
}

func (p studyPages) learn(w http.ResponseWriter, r *http.Request) {
	catalog, err := p.loadCatalog(r.Context())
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
	renderStudyPage(w, p.learnPage, data)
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

func logoutConfirmation(page *template.Template) http.HandlerFunc {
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
