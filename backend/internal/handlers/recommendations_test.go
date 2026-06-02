package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRecommendationLimit(t *testing.T) {
	t.Run("free ignores requested limit", func(t *testing.T) {
		n := 500
		limit, ok := recommendationLimit(false, &n)
		assert.True(t, ok)
		assert.Equal(t, 10, limit)
	})

	t.Run("premium default", func(t *testing.T) {
		limit, ok := recommendationLimit(true, nil)
		assert.True(t, ok)
		assert.Equal(t, 200, limit)
	})

	t.Run("premium honors requested limit", func(t *testing.T) {
		n := 5000
		limit, ok := recommendationLimit(true, &n)
		assert.True(t, ok)
		assert.Equal(t, 5000, limit)
	})

	t.Run("invalid limit", func(t *testing.T) {
		n := 0
		_, ok := recommendationLimit(true, &n)
		assert.False(t, ok)
	})
}
