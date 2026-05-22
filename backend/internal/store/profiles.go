package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

type CandidateRow struct {
	ID                     uuid.UUID
	UserID                 uuid.UUID
	FullName               string
	Phone                  *string
	Education              string
	Major                  *string
	YearsOfExperience      int
	Skills                 []string
	ResumeFileURL          *string
	JobSearchPreferences   json.RawMessage
	QuestionnaireResponses json.RawMessage
	LocationName           *string
	Latitude               *float64
	Longitude              *float64
	UpdatedAt              time.Time
}

type CompanyRow struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	CompanyName string
	Description *string
	Website     *string
	CreatedAt   time.Time
}

func (s *Store) CandidateProfileExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx,
		`SELECT 1 FROM candidate_profiles WHERE user_id = $1`, userID,
	).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) GetCandidateByUserID(ctx context.Context, userID uuid.UUID) (*CandidateRow, error) {
	return s.scanCandidate(ctx,
		`SELECT id, user_id, full_name, phone, education, major, years_of_experience, skills,
		        resume_file_url, job_search_preferences, questionnaire_responses,
		        location_name, latitude::float8, longitude::float8, updated_at
		 FROM candidate_profiles WHERE user_id = $1`, userID)
}

func (s *Store) GetCandidateByID(ctx context.Context, id uuid.UUID) (*CandidateRow, error) {
	return s.scanCandidate(ctx,
		`SELECT id, user_id, full_name, phone, education, major, years_of_experience, skills,
		        resume_file_url, job_search_preferences, questionnaire_responses,
		        location_name, latitude::float8, longitude::float8, updated_at
		 FROM candidate_profiles WHERE id = $1`, id)
}

func (s *Store) scanCandidate(ctx context.Context, q string, arg any) (*CandidateRow, error) {
	var r CandidateRow
	var lat, lng *float64
	err := s.Pool.QueryRow(ctx, q, arg).Scan(
		&r.ID, &r.UserID, &r.FullName, &r.Phone, &r.Education, &r.Major,
		&r.YearsOfExperience, &r.Skills, &r.ResumeFileURL,
		&r.JobSearchPreferences, &r.QuestionnaireResponses,
		&r.LocationName, &lat, &lng, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.Latitude, r.Longitude = lat, lng
	return &r, nil
}

type CandidateInput struct {
	FullName               string
	Phone                  *string
	Education              string
	Major                  *string
	YearsOfExperience      int
	Skills                 []string
	JobSearchPreferences   json.RawMessage
	QuestionnaireResponses json.RawMessage
	LocationName           *string
	Latitude               *float64
	Longitude              *float64
	Embedding              *pgvector.Vector
}

func (s *Store) CreateCandidate(ctx context.Context, userID uuid.UUID, in CandidateInput) (*CandidateRow, error) {
	prefs := in.JobSearchPreferences
	if prefs == nil {
		prefs = json.RawMessage(`{}`)
	}
	quest := in.QuestionnaireResponses
	if quest == nil {
		quest = json.RawMessage(`{}`)
	}
	var id uuid.UUID
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO candidate_profiles (
			user_id, full_name, phone, education, major, years_of_experience, skills,
			job_search_preferences, questionnaire_responses,
			location_name, latitude, longitude, profile_embedding
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id`,
		userID, in.FullName, in.Phone, in.Education, in.Major, in.YearsOfExperience, in.Skills,
		prefs, quest, in.LocationName, in.Latitude, in.Longitude, in.Embedding,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetCandidateByID(ctx, id)
}

func (s *Store) UpdateCandidate(ctx context.Context, userID uuid.UUID, in CandidateInput) (*CandidateRow, error) {
	prefs := in.JobSearchPreferences
	if prefs == nil {
		prefs = json.RawMessage(`{}`)
	}
	quest := in.QuestionnaireResponses
	if quest == nil {
		quest = json.RawMessage(`{}`)
	}
	_, err := s.Pool.Exec(ctx,
		`UPDATE candidate_profiles SET
			full_name=$2, phone=$3, education=$4, major=$5, years_of_experience=$6, skills=$7,
			job_search_preferences=$8, questionnaire_responses=$9,
			location_name=$10, latitude=$11, longitude=$12, profile_embedding=$13,
			updated_at=NOW()
		 WHERE user_id=$1`,
		userID, in.FullName, in.Phone, in.Education, in.Major, in.YearsOfExperience, in.Skills,
		prefs, quest, in.LocationName, in.Latitude, in.Longitude, in.Embedding,
	)
	if err != nil {
		return nil, err
	}
	return s.GetCandidateByUserID(ctx, userID)
}

func (s *Store) UpdateQuestionnaire(ctx context.Context, userID uuid.UUID, q json.RawMessage) (*CandidateRow, error) {
	res, err := s.Pool.Exec(ctx,
		`UPDATE candidate_profiles SET questionnaire_responses=$2, updated_at=NOW() WHERE user_id=$1`,
		userID, q,
	)
	if err != nil {
		return nil, err
	}
	if res.RowsAffected() == 0 {
		return nil, pgx.ErrNoRows
	}
	return s.GetCandidateByUserID(ctx, userID)
}

func (s *Store) UpdateResumeURL(ctx context.Context, userID uuid.UUID, url string) error {
	_, err := s.Pool.Exec(ctx,
		`UPDATE candidate_profiles SET resume_file_url=$2, updated_at=NOW() WHERE user_id=$1`,
		userID, url,
	)
	return err
}

func (s *Store) CompanyExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `SELECT 1 FROM companies WHERE user_id = $1`, userID).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) GetCompanyByUserID(ctx context.Context, userID uuid.UUID) (*CompanyRow, error) {
	var r CompanyRow
	err := s.Pool.QueryRow(ctx,
		`SELECT id, user_id, company_name, description, website, created_at
		 FROM companies WHERE user_id = $1`, userID,
	).Scan(&r.ID, &r.UserID, &r.CompanyName, &r.Description, &r.Website, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

type CompanyInput struct {
	CompanyName string
	Description *string
	Website     *string
}

func (s *Store) CreateCompany(ctx context.Context, userID uuid.UUID, in CompanyInput) (*CompanyRow, error) {
	var id uuid.UUID
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO companies (user_id, company_name, description, website)
		 VALUES ($1,$2,$3,$4) RETURNING id`,
		userID, in.CompanyName, in.Description, in.Website,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetCompanyByUserID(ctx, userID)
}

func (s *Store) UpdateCompany(ctx context.Context, userID uuid.UUID, in CompanyInput) (*CompanyRow, error) {
	_, err := s.Pool.Exec(ctx,
		`UPDATE companies SET company_name=$2, description=$3, website=$4 WHERE user_id=$1`,
		userID, in.CompanyName, in.Description, in.Website,
	)
	if err != nil {
		return nil, err
	}
	return s.GetCompanyByUserID(ctx, userID)
}

func (s *Store) GetCandidateProfileEmbedding(ctx context.Context, userID uuid.UUID) (*pgvector.Vector, error) {
	var v *pgvector.Vector
	err := s.Pool.QueryRow(ctx,
		`SELECT profile_embedding FROM candidate_profiles WHERE user_id = $1`, userID,
	).Scan(&v)
	return v, err
}
