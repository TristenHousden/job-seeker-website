package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ApplicationRow struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	CandidateID uuid.UUID
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s *Store) CreateApplication(ctx context.Context, candidateID, jobID uuid.UUID) (*ApplicationRow, error) {
	var r ApplicationRow
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO applications (candidate_id, job_id)
		 VALUES ($1, $2)
		 RETURNING id, job_id, candidate_id, status, created_at, updated_at`,
		candidateID, jobID,
	).Scan(&r.ID, &r.JobID, &r.CandidateID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	return &r, err
}

func (s *Store) ListApplicationsForJob(ctx context.Context, jobID uuid.UUID) ([]ApplicationRow, []CandidateRow, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT a.id, a.job_id, a.candidate_id, a.status, a.created_at, a.updated_at,
		        cp.id, cp.user_id, cp.full_name, cp.phone, cp.education, cp.major,
		        cp.years_of_experience, cp.skills, cp.resume_file_url,
		        cp.job_search_preferences, cp.questionnaire_responses,
		        cp.location_name, cp.latitude::float8, cp.longitude::float8, cp.updated_at
		 FROM applications a
		 JOIN candidate_profiles cp ON cp.id = a.candidate_id
		 WHERE a.job_id = $1
		 ORDER BY a.created_at DESC`,
		jobID,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var apps []ApplicationRow
	var cands []CandidateRow
	for rows.Next() {
		var a ApplicationRow
		var c CandidateRow
		var lat, lng *float64
		if err := rows.Scan(
			&a.ID, &a.JobID, &a.CandidateID, &a.Status, &a.CreatedAt, &a.UpdatedAt,
			&c.ID, &c.UserID, &c.FullName, &c.Phone, &c.Education, &c.Major,
			&c.YearsOfExperience, &c.Skills, &c.ResumeFileURL,
			&c.JobSearchPreferences, &c.QuestionnaireResponses,
			&c.LocationName, &lat, &lng, &c.UpdatedAt,
		); err != nil {
			return nil, nil, err
		}
		c.Latitude, c.Longitude = lat, lng
		apps = append(apps, a)
		cands = append(cands, c)
	}
	return apps, cands, rows.Err()
}

type ApplicationWithJob struct {
	Application ApplicationRow
	Job         JobRow
}

func (s *Store) ListApplicationsForCandidate(ctx context.Context, candidateID uuid.UUID) ([]ApplicationWithJob, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT a.id, a.job_id, a.candidate_id, a.status, a.created_at, a.updated_at,
		        j.id, j.company_id, j.standard_title_id, j.title, j.description,
		        j.required_education, j.required_skills, j.years_of_experience, j.mode,
		        j.location_name, j.latitude::float8, j.longitude::float8, j.is_active, j.created_at
		 FROM applications a
		 JOIN jobs j ON j.id = a.job_id
		 WHERE a.candidate_id = $1
		 ORDER BY a.created_at DESC`,
		candidateID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ApplicationWithJob
	for rows.Next() {
		var aw ApplicationWithJob
		var lat, lng *float64
		if err := rows.Scan(
			&aw.Application.ID, &aw.Application.JobID, &aw.Application.CandidateID,
			&aw.Application.Status, &aw.Application.CreatedAt, &aw.Application.UpdatedAt,
			&aw.Job.ID, &aw.Job.CompanyID, &aw.Job.StandardTitleID, &aw.Job.Title, &aw.Job.Description,
			&aw.Job.RequiredEducation, &aw.Job.RequiredSkills, &aw.Job.YearsOfExperience, &aw.Job.Mode,
			&aw.Job.LocationName, &lat, &lng, &aw.Job.IsActive, &aw.Job.CreatedAt,
		); err != nil {
			return nil, err
		}
		aw.Job.Latitude, aw.Job.Longitude = lat, lng
		out = append(out, aw)
	}
	return out, rows.Err()
}

func (s *Store) GetApplication(ctx context.Context, id uuid.UUID) (*ApplicationRow, error) {
	var r ApplicationRow
	err := s.Pool.QueryRow(ctx,
		`SELECT id, job_id, candidate_id, status, created_at, updated_at
		 FROM applications WHERE id = $1`, id,
	).Scan(&r.ID, &r.JobID, &r.CandidateID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) UpdateApplicationStatus(ctx context.Context, id uuid.UUID, status string) (*ApplicationRow, error) {
	var r ApplicationRow
	err := s.Pool.QueryRow(ctx,
		`UPDATE applications SET status = $2, updated_at = NOW() WHERE id = $1
		 RETURNING id, job_id, candidate_id, status, created_at, updated_at`,
		id, status,
	).Scan(&r.ID, &r.JobID, &r.CandidateID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	return &r, err
}

func (s *Store) ApplicationExists(ctx context.Context, candidateID, jobID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx,
		`SELECT 1 FROM applications WHERE candidate_id = $1 AND job_id = $2`,
		candidateID, jobID,
	).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
