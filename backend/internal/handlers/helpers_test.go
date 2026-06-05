package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/store"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
)

func TestParseUUID(t *testing.T) {
	t.Run("valid UUID string", func(t *testing.T) {
		u, err := parseUUID("550e8400-e29b-41d4-a716-446655440000")
		assert.NoError(t, err)
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", u.String())
	})

	t.Run("invalid UUID string", func(t *testing.T) {
		_, err := parseUUID("not-a-uuid")
		assert.Error(t, err)
	})
}

func TestPtr(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		p := ptr(42)
		assert.Equal(t, 42, *p)
	})

	t.Run("string", func(t *testing.T) {
		p := ptr("hello")
		assert.Equal(t, "hello", *p)
	})
}

func TestPtrStr(t *testing.T) {
	t.Run("returns default when nil", func(t *testing.T) {
		result := ptrStr(nil, "default")
		assert.Equal(t, "default", result)
	})

	t.Run("returns value when non-nil", func(t *testing.T) {
		s := "actual"
		result := ptrStr(&s, "default")
		assert.Equal(t, "actual", result)
	})
}

func TestPtrInt(t *testing.T) {
	t.Run("returns default when nil", func(t *testing.T) {
		result := ptrInt(nil, 99)
		assert.Equal(t, 99, result)
	})

	t.Run("returns value when non-nil", func(t *testing.T) {
		n := 42
		result := ptrInt(&n, 99)
		assert.Equal(t, 42, result)
	})
}

func TestPtrVal(t *testing.T) {
	t.Run("returns default when nil", func(t *testing.T) {
		result := ptrVal[api.EducationLevel](nil, api.HighSchool)
		assert.Equal(t, api.EducationLevel("High School"), result)
	})

	t.Run("returns value when non-nil", func(t *testing.T) {
		s := api.EducationLevel("PhD")
		result := ptrVal(&s, api.EducationLevel("High School"))
		assert.Equal(t, api.EducationLevel("PhD"), result)
	})
}

func TestToAPICandidate(t *testing.T) {
	t.Run("converts all fields", func(t *testing.T) {
		now := time.Now()
		candID := uuid.New()
		userID := uuid.New()
		lat := 37.7749
		lng := -122.4194
		phone := "+1-555-1234"
		major := "Computer Science"
		resumeURL := "/uploads/resumes/abc.pdf"
		locName := "San Francisco, CA"

		row := store.CandidateRow{
			ID:                candID,
			UserID:            userID,
			FullName:          "Jane Doe",
			Phone:             &phone,
			Education:         "Bachelors Degree",
			Major:             &major,
			YearsOfExperience: 5,
			Skills:            []string{"Go", "Python"},
			ResumeFileURL:     &resumeURL,
			LocationName:      &locName,
			Latitude:          &lat,
			Longitude:         &lng,
			UpdatedAt:         now,
		}

		out := toAPICandidate(row)
		assert.Equal(t, openapi_types.UUID(candID), *out.Id)
		assert.Equal(t, "Jane Doe", *out.FullName)
		assert.Equal(t, "+1-555-1234", *out.Phone)
		assert.Equal(t, api.BachelorsDegree, *out.Education)
		assert.Equal(t, "Computer Science", *out.Major)
		assert.Equal(t, 5, *out.YearsOfExperience)
		assert.Equal(t, []string{"Go", "Python"}, *out.Skills)
		assert.Equal(t, "/uploads/resumes/abc.pdf", *out.ResumeFileUrl)
		assert.Equal(t, "San Francisco, CA", *out.LocationName)
		assert.Equal(t, float32(37.7749), *out.Latitude)
		assert.Equal(t, float32(-122.4194), *out.Longitude)
		assert.Equal(t, now.Unix(), out.UpdatedAt.Unix())
	})

	t.Run("nil coords and phone remain nil", func(t *testing.T) {
		row := store.CandidateRow{
			ID:                uuid.New(),
			FullName:          "No Coords",
			Education:         "PhD",
			YearsOfExperience: 0,
			UpdatedAt:         time.Now(),
		}
		out := toAPICandidate(row)
		assert.Nil(t, out.Phone)
		assert.Nil(t, out.Latitude)
		assert.Nil(t, out.Longitude)
		assert.Nil(t, out.Major)
		assert.Nil(t, out.ResumeFileUrl)
		assert.Nil(t, out.LocationName)
	})
}

func TestToAPICandidate_JobSearchPrefs(t *testing.T) {
	t.Run("unmarshals prefs and questionnaire JSON", func(t *testing.T) {
		prefsJSON := json.RawMessage(`{"desiredTitles":["Engineer"],"minSalary":80000}`)
		questJSON := json.RawMessage(`{"willingToRelocate":true}`)

		row := store.CandidateRow{
			ID:                     uuid.New(),
			FullName:               "Prefs User",
			Education:              "Masters Degree",
			YearsOfExperience:      3,
			JobSearchPreferences:   prefsJSON,
			QuestionnaireResponses: questJSON,
			UpdatedAt:              time.Now(),
		}

		out := toAPICandidate(row)
		assert.NotNil(t, out.JobSearchPreferences)
		assert.Equal(t, []string{"Engineer"}, *out.JobSearchPreferences.DesiredTitles)
		assert.Equal(t, float32(80000), *out.JobSearchPreferences.MinSalary)
		assert.NotNil(t, out.QuestionnaireResponses)
		assert.Equal(t, true, (*out.QuestionnaireResponses)["willingToRelocate"])
	})
}

func TestToAPIJob(t *testing.T) {
	t.Run("converts all fields", func(t *testing.T) {
		now := time.Now()
		jobID := uuid.New()
		companyID := uuid.New()
		stdTitleID := 42
		lat := 37.7749
		lng := -122.4194
		locName := "San Francisco, CA"
		companyName := "Acme Corp"
		distance := 10

		row := store.JobRow{
			ID:                jobID,
			CompanyID:         companyID,
			CompanyName:       &companyName,
			StandardTitleID:   &stdTitleID,
			Title:             "Software Engineer",
			Description:       "Build cool stuff",
			RequiredEducation: "Bachelors Degree",
			RequiredSkills:    []string{"Go", "React"},
			YearsOfExperience: 3,
			Mode:              "Remote",
			LocationName:      &locName,
			Latitude:          &lat,
			Longitude:         &lng,
			IsActive:          true,
			CreatedAt:         now,
			DistanceKm:        &distance,
		}

		out := toAPIJob(row)
		assert.Equal(t, openapi_types.UUID(jobID), *out.Id)
		assert.Equal(t, openapi_types.UUID(companyID), *out.CompanyId)
		assert.Equal(t, "Acme Corp", *out.CompanyName)
		assert.Equal(t, 42, *out.StandardTitleId)
		assert.Equal(t, "Software Engineer", *out.Title)
		assert.Equal(t, "Build cool stuff", *out.Description)
		assert.Equal(t, api.BachelorsDegree, *out.RequiredEducation)
		assert.Equal(t, []string{"Go", "React"}, *out.RequiredSkills)
		assert.Equal(t, 3, *out.YearsOfExperience)
		assert.Equal(t, api.JobResponseWorkMode("Remote"), *out.WorkMode)
		assert.Equal(t, "San Francisco, CA", *out.LocationName)
		assert.Equal(t, float32(37.7749), *out.Latitude)
		assert.Equal(t, float32(-122.4194), *out.Longitude)
		assert.True(t, *out.IsActive)
		assert.Equal(t, float32(10), *out.DistanceKm)
		assert.Equal(t, now.Unix(), out.CreatedAt.Unix())
	})

	t.Run("nil fields remain nil", func(t *testing.T) {
		row := store.JobRow{
			ID:                uuid.New(),
			CompanyID:         uuid.New(),
			Title:             "Dev",
			Description:       "Work",
			RequiredEducation: "High School",
			RequiredSkills:    nil,
			Mode:              "On-site",
			IsActive:          true,
			CreatedAt:         time.Now(),
		}
		out := toAPIJob(row)
		assert.Nil(t, out.StandardTitleId)
		assert.Nil(t, out.LocationName)
		assert.Nil(t, out.Latitude)
		assert.Nil(t, out.Longitude)
		assert.Nil(t, out.DistanceKm)
	})
}

func TestToAPIApplication(t *testing.T) {
	t.Run("converts application row", func(t *testing.T) {
		now := time.Now()
		appID := uuid.New()
		jobID := uuid.New()
		candID := uuid.New()

		row := store.ApplicationRow{
			ID:          appID,
			JobID:       jobID,
			CandidateID: candID,
			Status:      "pending",
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		out := toAPIApplication(row)
		assert.Equal(t, openapi_types.UUID(appID), *out.Id)
		assert.Equal(t, openapi_types.UUID(jobID), *out.JobId)
		assert.Equal(t, openapi_types.UUID(candID), *out.CandidateId)
		assert.Equal(t, api.ApplicationStatus("pending"), *out.Status)
		assert.Equal(t, now.Unix(), out.CreatedAt.Unix())
		assert.Equal(t, now.Unix(), out.UpdatedAt.Unix())
	})
}

func TestToAPICompany(t *testing.T) {
	t.Run("converts company row", func(t *testing.T) {
		now := time.Now()
		companyID := uuid.New()
		desc := "A great company"
		website := "https://example.com"

		row := store.CompanyRow{
			ID:          companyID,
			UserID:      uuid.New(),
			CompanyName: "Acme Corp",
			Description: &desc,
			Website:     &website,
			CreatedAt:   now,
		}

		out := toAPICompany(row)
		assert.Equal(t, openapi_types.UUID(companyID), *out.Id)
		assert.Equal(t, "Acme Corp", *out.CompanyName)
		assert.Equal(t, "A great company", *out.Description)
		assert.Equal(t, "https://example.com", *out.Website)
		assert.Equal(t, now.Unix(), out.CreatedAt.Unix())
	})
}

func TestCandidateProfileText_WithJSONPrefs(t *testing.T) {
	major := "Engineering"
	prefs := json.RawMessage(`{"desiredTitles":["Sr Engineer"]}`)
	text := candidateProfileText("Bob", []string{"Kubernetes"}, &major, "Bachelors Degree", prefs)
	assert.Contains(t, text, "Bob")
	assert.Contains(t, text, "Kubernetes")
	assert.Contains(t, text, "Engineering")
	assert.Contains(t, text, "Bachelors Degree")
	assert.Contains(t, text, `"desiredTitles"`)
}

func TestJobEmbedText_WithMultipleSkills(t *testing.T) {
	text := jobEmbedText("Full Stack Developer", "Web dev", []string{"Go", "React", "PostgreSQL", "Docker"})
	assert.Contains(t, text, "Full Stack Developer")
	assert.Contains(t, text, "Web dev")
	assert.Contains(t, text, "Go React PostgreSQL Docker")
}

func TestValidateMockPayment_EdgeCases(t *testing.T) {
	t.Run("empty card number fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "",
			CardExpiry: "12/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardNumber is required")
	})

	t.Run("card number too short fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "411111111111",
			CardExpiry: "12/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardNumber length is invalid")
	})

	t.Run("expired card fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "4111111111111111",
			CardExpiry: "01/20",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardExpiry is expired")
	})
}

func TestParseUUID_EmptyString(t *testing.T) {
	_, err := parseUUID("")
	assert.Error(t, err)
}

func TestToAPICandidate_NilSkills(t *testing.T) {
	t.Run("nil skills become pointer to nil slice", func(t *testing.T) {
		row := store.CandidateRow{
			ID:                uuid.New(),
			FullName:          "No Skills",
			Education:         "High School",
			YearsOfExperience: 0,
			Skills:            nil,
			UpdatedAt:         time.Now(),
		}
		out := toAPICandidate(row)
		assert.NotNil(t, out.Skills)
		assert.Nil(t, *out.Skills)
	})
}
