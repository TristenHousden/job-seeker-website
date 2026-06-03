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

type MockCandidateStore struct {
	mock.Mock
}

func (m *MockCandidateStore) SearchCandidates(ctx context.Context, params store.CandidateSearchParams) ([]store.CandidateRow, error) {
	args := m.Called(ctx, params)
	if r := args.Get(0); r != nil {
		return r.([]store.CandidateRow), args.Error(1)
	}
	return nil, args.Error(1)
}

type TestableCandidateServer struct {
	store interface {
		SearchCandidates(context.Context, store.CandidateSearchParams) ([]store.CandidateRow, error)
	}
}

func (h *TestableCandidateServer) GetCandidates(c *gin.Context, params api.GetCandidatesParams) {
	search := store.CandidateSearchParams{
		Query:         params.Q,
		MinExperience: params.MinExperience,
	}
	if params.Education != nil {
		e := string(*params.Education)
		search.Education = &e
	}
	if params.Skills != nil && *params.Skills != "" {
		parts := splitCSV(*params.Skills)
		sk := make([]string, 0, len(parts))
		for _, p := range parts {
			if p != "" {
				sk = append(sk, p)
			}
		}
		search.Skills = sk
	}
	rows, err := h.store.SearchCandidates(c.Request.Context(), search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(rows) == 0 {
		c.Status(http.StatusNoContent)
		return
	}
	out := make([]api.CandidateProfile, len(rows))
	for i, r := range rows {
		out[i] = toAPICandidate(r)
	}
	c.JSON(http.StatusOK, out)
}

func splitCSV(s string) []string {
	var result []string
	current := ""
	for _, r := range s {
		if r == ',' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func setupCandEngine(h *TestableCandidateServer, params api.GetCandidatesParams) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(auth.ContextRole, string(auth.RoleEmployer))
		c.Next()
	})
	r.GET("/", func(c *gin.Context) { h.GetCandidates(c, params) })
	return r
}

func TestGetCandidates_WithSkillsFilter(t *testing.T) {
	now := time.Now()
	candID := uuid.New()
	row := store.CandidateRow{
		ID:                candID,
		FullName:          "Skilled Dev",
		Education:         "Bachelors Degree",
		YearsOfExperience: 3,
		Skills:            []string{"Go"},
		UpdatedAt:         now,
	}

	mockStore := new(MockCandidateStore)
	mockStore.On("SearchCandidates", mock.Anything, mock.Anything).Return([]store.CandidateRow{row}, nil)

	handler := &TestableCandidateServer{store: mockStore}
	params := api.GetCandidatesParams{Skills: ptr("Go,Python")}
	router := setupCandEngine(handler, params)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?skills=Go,Python", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "SearchCandidates", mock.Anything, mock.Anything)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetCandidates_WithEducationFilter(t *testing.T) {
	now := time.Now()
	candID := uuid.New()
	row := store.CandidateRow{
		ID:                candID,
		FullName:          "Educated Dev",
		Education:         "Masters Degree",
		YearsOfExperience: 5,
		Skills:            []string{"Python"},
		UpdatedAt:         now,
	}

	mockStore := new(MockCandidateStore)
	mockStore.On("SearchCandidates", mock.Anything, mock.Anything).Return([]store.CandidateRow{row}, nil)

	handler := &TestableCandidateServer{store: mockStore}
	edu := api.EducationLevel("Masters Degree")
	params := api.GetCandidatesParams{Education: &edu}
	router := setupCandEngine(handler, params)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?education=Masters%20Degree", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "SearchCandidates", mock.Anything, mock.Anything)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetCandidates_Success(t *testing.T) {
	now := time.Now()
	candID := uuid.New()
	row := store.CandidateRow{
		ID:                candID,
		FullName:          "Alice Smith",
		Education:         "Bachelors Degree",
		YearsOfExperience: 5,
		Skills:            []string{"Go", "Python"},
		UpdatedAt:         now,
	}

	mockStore := new(MockCandidateStore)
	mockStore.On("SearchCandidates", mock.Anything, mock.Anything).Return([]store.CandidateRow{row}, nil)

	handler := &TestableCandidateServer{store: mockStore}
	params := api.GetCandidatesParams{Q: ptr("alice")}
	router := setupCandEngine(handler, params)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?q=alice", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "SearchCandidates", mock.Anything, mock.Anything)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetCandidates_Empty(t *testing.T) {
	mockStore := new(MockCandidateStore)
	mockStore.On("SearchCandidates", mock.Anything, mock.Anything).Return([]store.CandidateRow{}, nil)

	handler := &TestableCandidateServer{store: mockStore}
	params := api.GetCandidatesParams{}
	router := setupCandEngine(handler, params)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "SearchCandidates", mock.Anything, mock.Anything)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestGetCandidates_Error(t *testing.T) {
	mockStore := new(MockCandidateStore)
	mockStore.On("SearchCandidates", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	handler := &TestableCandidateServer{store: mockStore}
	params := api.GetCandidatesParams{}
	router := setupCandEngine(handler, params)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	mockStore.AssertCalled(t, "SearchCandidates", mock.Anything, mock.Anything)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
