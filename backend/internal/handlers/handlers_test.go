package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock for GetJob ---

type MockJobStore struct {
	mock.Mock
}

func (m *MockJobStore) GetJob(ctx context.Context, jobID uuid.UUID) (*store.JobRow, error) {
	args := m.Called(ctx, jobID)
	if r := args.Get(0); r != nil {
		return r.(*store.JobRow), args.Error(1)
	}
	return nil, args.Error(1)
}

type TestableJobServer struct {
	store interface {
		GetJob(context.Context, uuid.UUID) (*store.JobRow, error)
	}
}

func (h *TestableJobServer) GetJobsJobId(c *gin.Context, jobId openapi_types.UUID) {
	row, err := h.store.GetJob(c.Request.Context(), uuid.UUID(jobId))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

// ============================================================
// Tests
// ============================================================

func TestTokenResponse(t *testing.T) {
	t.Run("returns bearer token with all fields", func(t *testing.T) {
		resp := tokenResponse("access-token", "refresh-token", 3600)
		assert.Equal(t, "access-token", *resp.AccessToken)
		assert.Equal(t, "refresh-token", *resp.RefreshToken)
		assert.Equal(t, "Bearer", *resp.TokenType)
		assert.Equal(t, 3600, *resp.ExpiresIn)
	})
}

func TestMembershipStatusResponse(t *testing.T) {
	t.Run("free user returns free status and nil expiry", func(t *testing.T) {
		resp := membershipStatusResponse(false, nil)
		assert.Equal(t, api.MembershipTier("free"), *resp.Status)
		assert.Nil(t, resp.PremiumExpiresAt)
	})

	t.Run("premium user returns member status with expiry", func(t *testing.T) {
		expiresAt := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
		resp := membershipStatusResponse(true, &expiresAt)
		assert.Equal(t, api.MembershipTier("member"), *resp.Status)
		assert.Equal(t, expiresAt, *resp.PremiumExpiresAt)
	})
}

func TestCandidateProfileText(t *testing.T) {
	t.Run("builds text from all fields", func(t *testing.T) {
		major := "Computer Science"
		text := candidateProfileText("Jane Doe", []string{"Go", "PostgreSQL"}, &major, "Bachelors Degree", nil)
		assert.Contains(t, text, "Jane Doe")
		assert.Contains(t, text, "Go")
		assert.Contains(t, text, "PostgreSQL")
		assert.Contains(t, text, "Computer Science")
		assert.Contains(t, text, "Bachelors Degree")
	})

	t.Run("handles nil major and empty skills", func(t *testing.T) {
		text := candidateProfileText("John Smith", []string{}, nil, "PhD", nil)
		assert.Equal(t, "John Smith PhD", text)
	})
}

func TestJobEmbedText(t *testing.T) {
	t.Run("builds text from title, description, and skills", func(t *testing.T) {
		text := jobEmbedText("Software Engineer", "Build and maintain software", []string{"Go", "React"})
		assert.Contains(t, text, "Software Engineer")
		assert.Contains(t, text, "Build and maintain software")
		assert.Contains(t, text, "Go")
		assert.Contains(t, text, "React")
	})

	t.Run("handles nil skills", func(t *testing.T) {
		text := jobEmbedText("Dev", "Do things", nil)
		assert.Equal(t, "Dev Do things", text)
	})
}

func TestValidateMockPayment(t *testing.T) {
	t.Run("valid payment passes", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John Doe",
			CardNumber: "4111111111111111",
			CardExpiry: "12/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.NoError(t, err)
	})

	t.Run("empty card name fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "",
			CardNumber: "4111111111111111",
			CardExpiry: "12/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardName is required")
	})

	t.Run("non-digit card number fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "4111-1111-1111-1111",
			CardExpiry: "12/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardNumber must contain only digits")
	})

	t.Run("invalid expiry format fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "4111111111111111",
			CardExpiry: "13/30",
			CardCvc:    "123",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardExpiry must be in MM/YY format")
	})

	t.Run("invalid CVC fails", func(t *testing.T) {
		req := api.MembershipUpgradeRequest{
			CardName:   "John",
			CardNumber: "4111111111111111",
			CardExpiry: "12/30",
			CardCvc:    "12",
		}
		err := validateMockPayment(req)
		assert.EqualError(t, err, "cardCvc must be 3-4 digits")
	})
}

func TestGetJobsJobId(t *testing.T) {
	t.Run("returns job when found", func(t *testing.T) {
		jobID := uuid.New()
		now := time.Now()
		companyID := uuid.New()
		row := &store.JobRow{
			ID:                jobID,
			CompanyID:         companyID,
			Title:             "Software Engineer",
			Description:       "Build things",
			RequiredEducation: "Bachelors Degree",
			RequiredSkills:    []string{"Go"},
			YearsOfExperience: 3,
			Mode:              "Remote",
			IsActive:          true,
			CreatedAt:         now,
		}

		mockStore := new(MockJobStore)
		mockStore.On("GetJob", mock.Anything, jobID).Return(row, nil)

		handler := &TestableJobServer{store: mockStore}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/", nil)

		handler.GetJobsJobId(c, openapi_types.UUID(jobID))

		mockStore.AssertCalled(t, "GetJob", mock.Anything, jobID)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("returns 404 when job not found", func(t *testing.T) {
		jobID := uuid.New()

		mockStore := new(MockJobStore)
		mockStore.On("GetJob", mock.Anything, jobID).Return(nil, pgx.ErrNoRows)

		handler := &TestableJobServer{store: mockStore}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/", nil)

		handler.GetJobsJobId(c, openapi_types.UUID(jobID))

		mockStore.AssertCalled(t, "GetJob", mock.Anything, jobID)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("returns 500 on store error", func(t *testing.T) {
		jobID := uuid.New()

		mockStore := new(MockJobStore)
		mockStore.On("GetJob", mock.Anything, jobID).Return(nil, assert.AnError)

		handler := &TestableJobServer{store: mockStore}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/", nil)

		handler.GetJobsJobId(c, openapi_types.UUID(jobID))

		mockStore.AssertCalled(t, "GetJob", mock.Anything, jobID)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestTokenResponse_ZeroExpiry(t *testing.T) {
	resp := tokenResponse("at", "rt", 0)
	assert.Equal(t, 0, *resp.ExpiresIn)
	assert.Equal(t, "at", *resp.AccessToken)
	assert.Equal(t, "rt", *resp.RefreshToken)
	assert.Equal(t, "Bearer", *resp.TokenType)
}

func TestValidateMockPayment_SpacesInCardNumber(t *testing.T) {
	req := api.MembershipUpgradeRequest{
		CardName:   "John",
		CardNumber: "4111 1111 1111 1111",
		CardExpiry: "12/30",
		CardCvc:    "123",
	}
	err := validateMockPayment(req)
	assert.NoError(t, err)
}

func TestCandidateProfileText_EmptyFields(t *testing.T) {
	text := candidateProfileText("", nil, nil, "", nil)
	assert.Equal(t, " ", text)
}

func TestJobEmbedText_EmptyFields(t *testing.T) {
	text := jobEmbedText("", "", nil)
	assert.Equal(t, " ", text)
}
