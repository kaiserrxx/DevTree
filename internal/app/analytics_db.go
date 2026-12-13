package app

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func loadAnalyticsCatalog(ctx context.Context, db *pgxpool.Pool) (AnalyticsCatalog, error) {
	var track string
	if userID, ok := ctx.Value(accountUserKey{}).(int64); ok {
		if err := db.QueryRow(ctx, "SELECT learning_track FROM public.users WHERE id = $1", userID).Scan(&track); err != nil {
			return AnalyticsCatalog{}, err
		}
	}
	rows, err := db.Query(ctx, `
		SELECT s.code, s.name, s.description, COALESCE(p.status, 'not_started'), p.first_studied_at,
			ARRAY(
				SELECT prerequisite.code
				FROM public.dependencies AS d
				JOIN public.skills AS prerequisite ON prerequisite.id = d.prerequisite_id
				WHERE d.skill_id = s.id
				ORDER BY prerequisite.id
			)
		FROM public.skills AS s
		LEFT JOIN public.skill_progress AS p ON p.skill_id = s.id AND p.profile_id = $1
		ORDER BY s.id
	`, ProfileID(ctx))
	if err != nil {
		return AnalyticsCatalog{}, err
	}
	defer rows.Close()

	catalog := AnalyticsCatalog{
		Track:    track,
		Skills:   make(map[string]AnalyticsSkill),
		Progress: make(map[string]SkillProgress),
	}
	for rows.Next() {
		var skill AnalyticsSkill
		var progress SkillProgress
		var prerequisites []string
		if err := rows.Scan(&skill.Code, &skill.Name, &skill.Description, &progress.Status, &progress.FirstStudiedAt, &prerequisites); err != nil {
			return AnalyticsCatalog{}, err
		}
		catalog.Codes = append(catalog.Codes, skill.Code)
		catalog.Skills[skill.Code] = skill
		catalog.Progress[skill.Code] = progress
		for _, code := range prerequisites {
			catalog.Dependencies = append(catalog.Dependencies, SkillDependency{SkillCode: skill.Code, PrerequisiteCode: code})
		}
	}
	if err := rows.Err(); err != nil {
		return AnalyticsCatalog{}, err
	}
	return catalog, nil
}
