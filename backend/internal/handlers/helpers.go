package handlers

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/store"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/pgvector/pgvector-go"
)

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func ptr[T any](v T) *T { return &v }

func tokenResponse(access, refresh string, expiresIn int) api.TokenResponse {
	tt := "Bearer"
	return api.TokenResponse{
		AccessToken:  &access,
		RefreshToken: &refresh,
		TokenType:    &tt,
		ExpiresIn:    &expiresIn,
	}
}

func (h *Server) resolveCoords(ctx context.Context, locationName *string, lat, lng *float32) (*float64, *float64, error) {
	if lat != nil && lng != nil {
		return ptr(float64(*lat)), ptr(float64(*lng)), nil
	}
	if locationName == nil || strings.TrimSpace(*locationName) == "" {
		return nil, nil, nil
	}
	if h.geo == nil {
		log.Printf("Warning: geocoding not configured (missing GEOAPIFY_API_KEY). Location %q will not have coordinates.", *locationName)
		return nil, nil, nil
	}
	la, ln, err := h.geo.Geocode(ctx, *locationName)
	if err != nil {
		log.Printf("Warning: geocoding failed for %q: %v. Storing profile/job without coordinates.", *locationName, err)
		return nil, nil, nil
	}
	return &la, &ln, nil
}

func (h *Server) embedOptional(ctx context.Context, text string) *pgvector.Vector {
	if h.embed == nil {
		return nil
	}
	v, err := h.embed.Embed(ctx, text)
	if err != nil {
		return nil
	}
	return &v
}

func candidateProfileText(fullName string, skills []string, major *string, education string, prefs json.RawMessage) string {
	var b strings.Builder
	b.WriteString(fullName)
	b.WriteString(" ")
	b.WriteString(education)
	if major != nil {
		b.WriteString(" ")
		b.WriteString(*major)
	}
	if len(skills) > 0 {
		b.WriteString(" ")
		b.WriteString(strings.Join(skills, " "))
	}
	if len(prefs) > 0 {
		b.WriteString(" ")
		b.Write(prefs)
	}
	return b.String()
}

func jobEmbedText(title, description string, skills []string) string {
	var b strings.Builder
	b.WriteString(title)
	b.WriteString(" ")
	b.WriteString(description)
	if len(skills) > 0 {
		b.WriteString(" ")
		b.WriteString(strings.Join(skills, " "))
	}
	return b.String()
}

func toAPICandidate(r store.CandidateRow) api.CandidateProfile {
	id := openapi_types.UUID(r.ID)
	edu := api.EducationLevel(r.Education)
	skills := r.Skills
	var prefs *api.JobSearchPreferences
	if len(r.JobSearchPreferences) > 0 {
		var p api.JobSearchPreferences
		_ = json.Unmarshal(r.JobSearchPreferences, &p)
		prefs = &p
	}
	var quest *api.QuestionnaireResponses
	if len(r.QuestionnaireResponses) > 0 {
		var q api.QuestionnaireResponses
		_ = json.Unmarshal(r.QuestionnaireResponses, &q)
		quest = &q
	}
	out := api.CandidateProfile{
		Id:                     &id,
		FullName:               &r.FullName,
		Phone:                  r.Phone,
		Education:              &edu,
		Major:                  r.Major,
		YearsOfExperience:      &r.YearsOfExperience,
		Skills:                 &skills,
		ResumeFileUrl:          r.ResumeFileURL,
		LocationName:           r.LocationName,
		JobSearchPreferences:   prefs,
		QuestionnaireResponses: quest,
		UpdatedAt:              &r.UpdatedAt,
	}
	if r.Latitude != nil {
		f := float32(*r.Latitude)
		out.Latitude = &f
	}
	if r.Longitude != nil {
		f := float32(*r.Longitude)
		out.Longitude = &f
	}
	return out
}

func toAPIJob(r store.JobRow) api.JobResponse {
	id := openapi_types.UUID(r.ID)
	cid := openapi_types.UUID(r.CompanyID)
	edu := api.EducationLevel(r.RequiredEducation)
	skills := r.RequiredSkills
	mode := api.JobResponseWorkMode(r.Mode)
	out := api.JobResponse{
		Id:                &id,
		CompanyId:         &cid,
		CompanyName:       r.CompanyName,
		StandardTitleId:   r.StandardTitleID,
		Title:             &r.Title,
		Description:       &r.Description,
		RequiredEducation: &edu,
		RequiredSkills:    &skills,
		YearsOfExperience: &r.YearsOfExperience,
		WorkMode:          &mode,
		LocationName:      r.LocationName,
		IsActive:          &r.IsActive,
		CreatedAt:         &r.CreatedAt,
	}
	if r.DistanceKm != nil {
		out.DistanceKm = ptr(float32(*r.DistanceKm))
	}
	if r.Latitude != nil {
		f := float32(*r.Latitude)
		out.Latitude = &f
	}
	if r.Longitude != nil {
		f := float32(*r.Longitude)
		out.Longitude = &f
	}
	return out
}

func toAPIApplication(a store.ApplicationRow) api.Application {
	id := openapi_types.UUID(a.ID)
	jid := openapi_types.UUID(a.JobID)
	cid := openapi_types.UUID(a.CandidateID)
	st := api.ApplicationStatus(a.Status)
	return api.Application{
		Id:          &id,
		JobId:       &jid,
		CandidateId: &cid,
		Status:      &st,
		CreatedAt:   &a.CreatedAt,
		UpdatedAt:   &a.UpdatedAt,
	}
}

func toAPICompany(r store.CompanyRow) api.CompanyProfile {
	id := openapi_types.UUID(r.ID)
	return api.CompanyProfile{
		Id:          &id,
		CompanyName: &r.CompanyName,
		Description: r.Description,
		Website:     r.Website,
		CreatedAt:   &r.CreatedAt,
	}
}

