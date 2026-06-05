package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

const jobSelectCore = `j.id, j.company_id, c.company_name, j.standard_title_id, j.title, j.description,
		j.required_education, j.required_skills, j.years_of_experience, j.mode,
		j.location_name, j.latitude::float8, j.longitude::float8, j.is_active, j.created_at`

const jobJoinCompanies = `FROM jobs j LEFT JOIN companies c ON c.id = j.company_id`

type JobRow struct {
	ID                uuid.UUID
	CompanyID         uuid.UUID
	CompanyName       *string
	StandardTitleID   *int
	Title             string
	Description       string
	RequiredEducation string
	RequiredSkills    []string
	YearsOfExperience int
	Mode              string
	LocationName      *string
	Latitude          *float64
	Longitude         *float64
	IsActive          bool
	CreatedAt         time.Time
	DistanceKm        *int
}

type JobSearchParams struct {
	TitleVector   *pgvector.Vector
	Keyword       *string
	WorkMode      *string
	EducationMin  *string
	MinExperience *int
	Lat           *float64
	Lng           *float64
	RadiusKm      int
	Limit         *int
}

type JobInput struct {
	CompanyID         uuid.UUID
	StandardTitleID   *int
	Title             string
	Description       string
	RequiredEducation string
	RequiredSkills    []string
	YearsOfExperience int
	Mode              string
	LocationName      *string
	Latitude          *float64
	Longitude         *float64
	Embedding         *pgvector.Vector
}

func (s *Store) CompanyIDForUser(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.Pool.QueryRow(ctx,
		`SELECT id FROM companies WHERE user_id = $1`, userID,
	).Scan(&id)
	return id, err
}

func (s *Store) JobOwnedByUser(ctx context.Context, jobID, userID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx,
		`SELECT 1 FROM jobs j
		 JOIN companies c ON c.id = j.company_id
		 WHERE j.id = $1 AND c.user_id = $2`,
		jobID, userID,
	).Scan(&n)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) GetJob(ctx context.Context, jobID uuid.UUID) (*JobRow, error) {
	return s.scanJobRow(ctx,
		`SELECT `+jobSelectCore+`, NULL::int `+jobJoinCompanies+` WHERE j.id = $1`, jobID)
}

func (s *Store) scanJobRow(ctx context.Context, query string, arg any) (*JobRow, error) {
	var r JobRow
	var lat, lng *float64
	var dist *int
	err := s.Pool.QueryRow(ctx, query, arg).Scan(
		&r.ID, &r.CompanyID, &r.CompanyName, &r.StandardTitleID, &r.Title, &r.Description,
		&r.RequiredEducation, &r.RequiredSkills, &r.YearsOfExperience, &r.Mode,
		&r.LocationName, &lat, &lng, &r.IsActive, &r.CreatedAt, &dist,
	)
	if err != nil {
		return nil, err
	}
	r.Latitude, r.Longitude = lat, lng
	r.DistanceKm = dist
	return &r, nil
}

func (s *Store) CreateJob(ctx context.Context, in JobInput) (*JobRow, error) {
	var id uuid.UUID
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO jobs (
			company_id, standard_title_id, title, description,
			required_education, required_skills, years_of_experience, mode,
			location_name, latitude, longitude, job_embedding
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id`,
		in.CompanyID, in.StandardTitleID, in.Title, in.Description,
		in.RequiredEducation, in.RequiredSkills, in.YearsOfExperience, in.Mode,
		in.LocationName, in.Latitude, in.Longitude, in.Embedding,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetJob(ctx, id)
}

func (s *Store) UpdateJob(ctx context.Context, jobID uuid.UUID, in JobInput) (*JobRow, error) {
	_, err := s.Pool.Exec(ctx,
		`UPDATE jobs SET
			standard_title_id=$2, title=$3, description=$4,
			required_education=$5, required_skills=$6, years_of_experience=$7, mode=$8,
			location_name=$9, latitude=$10, longitude=$11, job_embedding=$12
		 WHERE id=$1`,
		jobID, in.StandardTitleID, in.Title, in.Description,
		in.RequiredEducation, in.RequiredSkills, in.YearsOfExperience, in.Mode,
		in.LocationName, in.Latitude, in.Longitude, in.Embedding,
	)
	if err != nil {
		return nil, err
	}
	return s.GetJob(ctx, jobID)
}

func (s *Store) DeactivateJob(ctx context.Context, jobID uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `UPDATE jobs SET is_active = FALSE WHERE id = $1`, jobID)
	return err
}

func (s *Store) SearchJobs(ctx context.Context, p JobSearchParams) ([]JobRow, error) {
	var b strings.Builder
	args := []any{}
	n := 1

	b.WriteString(`SELECT ` + jobSelectCore)

	useGeo := p.Lat != nil && p.Lng != nil
	if useGeo {
		fmt.Fprintf(&b, `, (earth_distance(ll_to_earth($%d, $%d), ll_to_earth(j.latitude, j.longitude)) / 1000)::int`, n, n+1)
		args = append(args, *p.Lat, *p.Lng)
		n += 2
	} else {
		b.WriteString(`, NULL::int`)
	}

	b.WriteString(` ` + jobJoinCompanies + ` WHERE `)
	b.WriteString(activeJobSQL)

	if p.TitleVector != nil {
		b.WriteString(fmt.Sprintf(` AND j.standard_title_id IN (
			SELECT id FROM standard_job_titles ORDER BY title_embedding <=> $%d LIMIT 5
		)`, n))
		args = append(args, *p.TitleVector)
		n++
	}
	if p.Keyword != nil && *p.Keyword != "" {
		fmt.Fprintf(&b, ` AND j.search_vector @@ plainto_tsquery('english', $%d)`, n)
		args = append(args, *p.Keyword)
		n++
	}
	if p.WorkMode != nil {
		fmt.Fprintf(&b, ` AND j.mode = $%d::work_mode`, n)
		args = append(args, *p.WorkMode)
		n++
	}
	if p.EducationMin != nil {
		ord, ok := educationOrdinal(*p.EducationMin)
		if ok {
			fmt.Fprintf(&b, ` AND CASE j.required_education
				WHEN 'High School' THEN 0 WHEN 'Diploma' THEN 1
				WHEN 'Bachelors Degree' THEN 2 WHEN 'Masters Degree' THEN 3
				WHEN 'PhD' THEN 4 ELSE -1 END >= $%d`, n)
			args = append(args, ord)
			n++
		}
	}
	if p.MinExperience != nil {
		fmt.Fprintf(&b, ` AND j.years_of_experience >= $%d`, n)
		args = append(args, *p.MinExperience)
		n++
	}
	if useGeo {
		radiusM := p.RadiusKm * 1000
		fmt.Fprintf(&b, ` AND earth_box(ll_to_earth($%d, $%d), $%d) @> ll_to_earth(j.latitude, j.longitude)
			AND earth_distance(ll_to_earth($%d, $%d), ll_to_earth(j.latitude, j.longitude)) <= $%d`,
			n, n+1, n+2, n, n+1, n+2)
		args = append(args, *p.Lat, *p.Lng, radiusM)
		n += 3
		b.WriteString(fmt.Sprintf(` ORDER BY earth_distance(ll_to_earth($%d, $%d), ll_to_earth(j.latitude, j.longitude)) ASC`, n-3, n-2))
	} else {
		b.WriteString(` ORDER BY j.created_at DESC`)
	}

	if p.Limit != nil {
		fmt.Fprintf(&b, ` LIMIT %d`, *p.Limit)
	}

	rows, err := s.Pool.Query(ctx, b.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanJobRows(rows)
}

func scanJobRows(rows pgx.Rows) ([]JobRow, error) {
	var out []JobRow
	for rows.Next() {
		var r JobRow
		var lat, lng *float64
		var dist *int
		if err := rows.Scan(
			&r.ID, &r.CompanyID, &r.CompanyName, &r.StandardTitleID, &r.Title, &r.Description,
			&r.RequiredEducation, &r.RequiredSkills, &r.YearsOfExperience, &r.Mode,
			&r.LocationName, &lat, &lng, &r.IsActive, &r.CreatedAt, &dist,
		); err != nil {
			return nil, err
		}
		r.Latitude, r.Longitude = lat, lng
		r.DistanceKm = dist
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RecommendJobsForCandidate(ctx context.Context, userID uuid.UUID, limit int) ([]JobRow, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT `+jobSelectCore+`, NULL::int `+jobJoinCompanies+`
		 CROSS JOIN (
		   SELECT profile_embedding FROM candidate_profiles WHERE user_id = $1
		 ) cp
		 WHERE `+activeJobSQL+` AND cp.profile_embedding IS NOT NULL AND j.job_embedding IS NOT NULL
		 ORDER BY j.job_embedding <=> cp.profile_embedding
		 LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanJobRows(rows)
}

// ListRecentActiveJobs returns active jobs ordered by newest first (browse fallback).
func (s *Store) ListRecentActiveJobs(ctx context.Context, limit int) ([]JobRow, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT `+jobSelectCore+`, NULL::int `+jobJoinCompanies+`
		 WHERE `+activeJobSQL+`
		 ORDER BY j.created_at DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanJobRows(rows)
}

func (s *Store) GetJobEmbedding(ctx context.Context, jobID uuid.UUID) (*pgvector.Vector, error) {
	var v *pgvector.Vector
	err := s.Pool.QueryRow(ctx, `SELECT job_embedding FROM jobs WHERE id = $1`, jobID).Scan(&v)
	return v, err
}

func (s *Store) JobExistsActive(ctx context.Context, jobID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx,
		`SELECT 1 FROM jobs j WHERE j.id = $1 AND `+activeJobSQL, jobID,
	).Scan(&n)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
