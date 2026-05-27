package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CandidateSearchParams struct {
	Query         *string
	Skills        []string
	MinExperience *int
	Education     *string
}

func (s *Store) SearchCandidates(ctx context.Context, p CandidateSearchParams) ([]CandidateRow, error) {
	var b strings.Builder
	args := []any{}
	n := 1

	b.WriteString(`SELECT id, user_id, full_name, phone, education, major, years_of_experience, skills,
		resume_file_url, job_search_preferences, questionnaire_responses,
		location_name, latitude::float8, longitude::float8, updated_at
		FROM candidate_profiles WHERE 1=1`)

	if p.Query != nil && *p.Query != "" {
		fmt.Fprintf(&b, ` AND to_tsvector('english', coalesce(full_name,'') || ' ' || coalesce(array_to_string(skills,' '),''))
			@@ plainto_tsquery('english', $%d)`, n)
		args = append(args, *p.Query)
		n++
	}
	if len(p.Skills) > 0 {
		fmt.Fprintf(&b, ` AND skills @> $%d::text[]`, n)
		args = append(args, p.Skills)
		n++
	}
	if p.MinExperience != nil {
		fmt.Fprintf(&b, ` AND years_of_experience >= $%d`, n)
		args = append(args, *p.MinExperience)
		n++
	}
	if p.Education != nil {
		fmt.Fprintf(&b, ` AND education = $%d::education_level`, n)
		args = append(args, *p.Education)
		n++
	}
	b.WriteString(` ORDER BY years_of_experience DESC LIMIT 100`)

	rows, err := s.Pool.Query(ctx, b.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CandidateRow
	for rows.Next() {
		var r CandidateRow
		var lat, lng *float64
		if err := rows.Scan(
			&r.ID, &r.UserID, &r.FullName, &r.Phone, &r.Education, &r.Major,
			&r.YearsOfExperience, &r.Skills, &r.ResumeFileURL,
			&r.JobSearchPreferences, &r.QuestionnaireResponses,
			&r.LocationName, &lat, &lng, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		r.Latitude, r.Longitude = lat, lng
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RecommendCandidatesForJob(ctx context.Context, jobID uuid.UUID, limit int) ([]CandidateRow, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT cp.id, cp.user_id, cp.full_name, cp.phone, cp.education, cp.major,
		        cp.years_of_experience, cp.skills, cp.resume_file_url,
		        cp.job_search_preferences, cp.questionnaire_responses,
		        cp.location_name, cp.latitude::float8, cp.longitude::float8, cp.updated_at
		 FROM candidate_profiles cp
		 CROSS JOIN (SELECT job_embedding FROM jobs WHERE id = $1) j
		 WHERE cp.profile_embedding IS NOT NULL AND j.job_embedding IS NOT NULL
		 ORDER BY cp.profile_embedding <=> j.job_embedding
		 LIMIT $2`,
		jobID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CandidateRow
	for rows.Next() {
		var r CandidateRow
		var lat, lng *float64
		if err := rows.Scan(
			&r.ID, &r.UserID, &r.FullName, &r.Phone, &r.Education, &r.Major,
			&r.YearsOfExperience, &r.Skills, &r.ResumeFileURL,
			&r.JobSearchPreferences, &r.QuestionnaireResponses,
			&r.LocationName, &lat, &lng, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		r.Latitude, r.Longitude = lat, lng
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) JobExists(ctx context.Context, jobID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `SELECT 1 FROM jobs WHERE id = $1`, jobID).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
