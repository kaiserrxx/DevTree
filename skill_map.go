package main

type skillMapView struct {
	Rows    []skillMapRow
	ShowAll bool
}

type skillMapRow struct {
	Title   string
	Skills  []*studyNode
	Columns int
	First   bool
	Last    bool
}

// Разделы карты задают порядок показа, а предпосылки берутся из каталога.
var skillMapSections = []struct {
	title string
	codes []string
}{
	{"", []string{"terminal", "git", "go", "python"}},
	{"Основы веба", []string{"http", "json", "rest", "go-errors", "fastapi"}},
	{"Работа с данными", []string{"sql", "postgresql", "transactions", "pgx", "python-db"}},
	{"Серверное приложение", []string{"testing", "auth", "docker", "deploy", "python-tests", "python-backend"}},
	{"Интерфейс", []string{"web-ui", "web-fetch"}},
	{"Интеграция", []string{"go-fullstack", "python-fullstack"}},
}

func buildSkillMap(groups []studyGroup, goalName string, maxColumns int) []skillMapRow {
	available := make(map[string]*studyNode)
	var nodes []*studyNode
	for _, group := range groups {
		for _, node := range group.Nodes {
			available[node.Code] = node
			nodes = append(nodes, node)
		}
	}
	if len(nodes) == 0 {
		return nil
	}

	rows := []skillMapRow{{Title: "Старт", Columns: 1, First: true}}
	for _, section := range skillMapSections {
		var skills []*studyNode
		for _, code := range section.codes {
			if node := available[code]; node != nil {
				skills = append(skills, node)
				delete(available, code)
			}
		}
		rows = appendSkillMapSection(rows, section.title, skills, maxColumns)
	}

	var other []*studyNode
	for _, node := range nodes {
		if available[node.Code] != nil {
			other = append(other, node)
			delete(available, node.Code)
		}
	}
	rows = appendSkillMapSection(rows, "Другие навыки", other, maxColumns)
	if goalName != "" {
		rows = append(rows, skillMapRow{Title: goalName, Columns: 1})
	}
	rows[len(rows)-1].Last = true
	return rows
}

func appendSkillMapSection(rows []skillMapRow, title string, skills []*studyNode, maxColumns int) []skillMapRow {
	if len(skills) == 0 {
		return rows
	}
	if title != "" {
		rows = append(rows, skillMapRow{Title: title, Columns: 1})
	}

	// Делим длинный раздел на близкие по размеру ряды.
	rowCount := (len(skills) + maxColumns - 1) / maxColumns
	columns := (len(skills) + rowCount - 1) / rowCount
	for len(skills) > 0 {
		count := min(columns, len(skills))
		rows = append(rows, skillMapRow{Skills: skills[:count], Columns: count})
		skills = skills[count:]
	}
	return rows
}
