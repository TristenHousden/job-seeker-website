package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockApplicationStore struct {
	mock.Mock
}

func (m *MockApplicationStore) GetCandidateByUserID(ctx context.Context, userID uuid.UUID) (*store.CandidateRow, error) {
	args := m.Called(ctx, userID)
	if r := args.Get(0); r != nil {
		return r.(*store.CandidateRow), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockApplicationStore) ListApplicationsForCandidate(ctx context.Context, candidateID uuid.UUID) ([]store.ApplicationWithJob, error) {
	args := m.Called(ctx, candidateID)
	if r := args.Get(0); r != nil {
		return r.([]store.ApplicationWithJob), args.Error(1)
	}
	return nil, args.Error(1)
}

type TestableApplicationServer struct {
	store interface {
		GetCandidateByUserID(context.Context, uuid.UUID) (*store.CandidateRow, error)
		ListApplicationsForCandidate(context.Context, uuid.UUID) ([]store.ApplicationWithJob, error)
	}
}

func (h *TestableApplicationServer) GetApplicationsMe(c *gin.Context) {
	uid, _ := auth.UserID(c)
	userID, _ := uuid.Parse(uid)
	ctx := c.Request.Context()

	cand, err := h.store.GetCandidateByUserID(ctx, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Caller is not a candidate"})
		return
	}

	rows, err := h.store.ListApplicationsForCandidate(ctx, cand.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(rows) == 0 {
		c.Status(http.StatusNoContent)
		return
	}
	type item struct {
		api.Application
		Job api.JobResponse `json:"job"`
	}
	out := make([]item, len(rows))
	for i, r := range rows {
		out[i].Application = toAPIApplication(r.Application)
		out[i].Job = toAPIJob(r.Job)
	}
	c.JSON(http.StatusOK, out)
}

func setupAppEngine(h *TestableApplicationServer, role string, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(auth.ContextRole, role)
		c.Set(auth.ContextUserID, userID)
		c.Next()
	})
	r.GET("/", h.GetApplicationsMe)
	return r
}

func TestGetApplicationsMe_Success(t *testing.T) {
	userID := uuid.New()
	candID := uuid.New()
	now := time.Now()

	mockStore := new(MockApplicationStore)
	mockStore.On("GetCandidateByUserID", mock.Anything, userID).Return(&store.CandidateRow{
		ID:       candID,
		UserID:   userID,
		FullName: "Jane Candidate",
	}, nil)
	mockStore.On("ListApplicationsForCandidate", mock.Anything, candID).Return([]store.ApplicationWithJob{
		{
			Application: store.ApplicationRow{
				ID:          uuid.New(),
				JobID:       uuid.New(),
				CandidateID: candID,
				Status:      "pending",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			Job: store.JobRow{
				ID:                uuid.New(),
				CompanyID:         uuid.New(),
				Title:             "Engineer",
				Description:       "Great job",
				RequiredEducation: "Bachelors Degree",
				Mode:              "Remote",
				IsActive:          true,
				CreatedAt:         now,
			},
		},
	}, nil)

	handler := &TestableApplicationServer{store: mockStore}
	router := setupAppEngine(handler, string(auth.RoleCandidate), userID.String())

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "GetCandidateByUserID", mock.Anything, userID)
	mockStore.AssertCalled(t, "ListApplicationsForCandidate", mock.Anything, candID)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetApplicationsMe_Empty(t *testing.T) {
	userID := uuid.New()
	candID := uuid.New()

	mockStore := new(MockApplicationStore)
	mockStore.On("GetCandidateByUserID", mock.Anything, userID).Return(&store.CandidateRow{
		ID:       candID,
		UserID:   userID,
		FullName: "Empty Apps",
	}, nil)
	mockStore.On("ListApplicationsForCandidate", mock.Anything, candID).Return([]store.ApplicationWithJob{}, nil)

	handler := &TestableApplicationServer{store: mockStore}
	router := setupAppEngine(handler, string(auth.RoleCandidate), userID.String())

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestGetApplicationsMe_StoreError(t *testing.T) {
	userID := uuid.New()
	candID := uuid.New()

	mockStore := new(MockApplicationStore)
	mockStore.On("GetCandidateByUserID", mock.Anything, userID).Return(&store.CandidateRow{
		ID:       candID,
		UserID:   userID,
		FullName: "App Error",
	}, nil)
	mockStore.On("ListApplicationsForCandidate", mock.Anything, candID).Return(nil, assert.AnError)

	handler := &TestableApplicationServer{store: mockStore}
	router := setupAppEngine(handler, string(auth.RoleCandidate), userID.String())

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "GetCandidateByUserID", mock.Anything, userID)
	mockStore.AssertCalled(t, "ListApplicationsForCandidate", mock.Anything, candID)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetApplicationsMe_Forbidden(t *testing.T) {
	userID := uuid.New()

	mockStore := new(MockApplicationStore)
	mockStore.On("GetCandidateByUserID", mock.Anything, userID).Return(nil, assert.AnError)

	handler := &TestableApplicationServer{store: mockStore}
	router := setupAppEngine(handler, string(auth.RoleCandidate), userID.String())

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "GetCandidateByUserID", mock.Anything, userID)
	assert.Equal(t, http.StatusForbidden, w.Code)
}
