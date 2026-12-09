package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func loadAnalyticsCatalog(ctx context.Context, db *pgxpool.Pool) (analyticsCatalog, error) {
	var track string
	if userID, ok := ctx.Value(accountUserKey{}).(int64); ok {
		if err := db.QueryRow(ctx, "SELECT learning_track FROM public.users WHERE id = $1", userID).Scan(&track); err != nil {
			return analyticsCatalog{}, err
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
	`, profileID(ctx))
	if err != nil {
		return analyticsCatalog{}, err
	}
	defer rows.Close()

	catalog := analyticsCatalog{
		Track:    track,
		Skills:   make(map[string]analyticsSkill),
		Progress: make(map[string]skillProgress),
	}
	for rows.Next() {
		var skill analyticsSkill
		var progress skillProgress
		var prerequisites []string
		if err := rows.Scan(&skill.Code, &skill.Name, &skill.Description, &progress.Status, &progress.FirstStudiedAt, &prerequisites); err != nil {
			return analyticsCatalog{}, err
		}
		catalog.Codes = append(catalog.Codes, skill.Code)
		catalog.Skills[skill.Code] = skill
		catalog.Progress[skill.Code] = progress
		for _, code := range prerequisites {
			catalog.Dependencies = append(catalog.Dependencies, skillDependency{SkillCode: skill.Code, PrerequisiteCode: code})
		}
	}
	if err := rows.Err(); err != nil {
		return analyticsCatalog{}, err
	}
	return catalog, nil
}
