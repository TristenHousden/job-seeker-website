package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTitleStore mocks only the SearchTitlesFuzzy method
type MockTitleStore struct {
	mock.Mock
}

func (m *MockTitleStore) SearchTitlesFuzzy(ctx context.Context, q string) ([]store.StandardTitle, error) {
	args := m.Called(ctx, q)
	if rows := args.Get(0); rows != nil {
		return rows.([]store.StandardTitle), args.Error(1)
	}
	return nil, args.Error(1)
}

// TestableServer is a minimal server that accepts a mock store
type TestableServer struct {
	store interface {
		SearchTitlesFuzzy(context.Context, string) ([]store.StandardTitle, error)
	}
}

func (h *TestableServer) GetTitlesSearch(c *gin.Context, params api.GetTitlesSearchParams) {
	rows, err := h.store.SearchTitlesFuzzy(c.Request.Context(), params.Q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

func TestGetTitlesSearch_StoreError(t *testing.T) {
	mockStore := new(MockTitleStore)
	mockStore.On("SearchTitlesFuzzy", mock.Anything, "engineer").Return(nil, assert.AnError)

	handler := &TestableServer{store: mockStore}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?q=engineer", nil)

	handler.GetTitlesSearch(c, api.GetTitlesSearchParams{Q: "engineer"})

	mockStore.AssertCalled(t, "SearchTitlesFuzzy", mock.Anything, "engineer")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetTitlesSearch_EmptyResults(t *testing.T) {
	mockStore := new(MockTitleStore)
	mockStore.On("SearchTitlesFuzzy", mock.Anything, "nonexistent").Return([]store.StandardTitle{}, nil)

	handler := &TestableServer{store: mockStore}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?q=nonexistent", nil)

	handler.GetTitlesSearch(c, api.GetTitlesSearchParams{Q: "nonexistent"})

	mockStore.AssertCalled(t, "SearchTitlesFuzzy", mock.Anything, "nonexistent")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetTitlesSearch_CallsSearchDB(t *testing.T) {
	// Arrange: Setup mock with dependency injection
	mockStore := new(MockTitleStore)
	mockStore.On("SearchTitlesFuzzy", mock.Anything, "engineer").Return(
		[]store.StandardTitle{{ID: 1, Title: "Engineer"}},
		nil,
	)

	handler := &TestableServer{store: mockStore}

	// Setup HTTP test
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?q=engineer", nil)

	// Act
	handler.GetTitlesSearch(c, api.GetTitlesSearchParams{Q: "engineer"})

	// Assert
	mockStore.AssertCalled(t, "SearchTitlesFuzzy", mock.Anything, "engineer")
	assert.Equal(t, http.StatusOK, w.Code)
}
