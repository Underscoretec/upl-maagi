package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/testutils"
)

func TestRedisCacheRepository_Creation(t *testing.T) {
	t.Run("creates repository successfully", func(t *testing.T) {
		// Setup mocks
		mockCache := &MockCacheManager{}
		mockLogger := &testutils.MockLogger{}

		// Execute
		repo := NewRedisCacheRepository(mockCache, mockLogger)

		// Assert
		assert.NotNil(t, repo)
		assert.Implements(t, (*domain.SearchCacheRepository)(nil), repo)
	})
}

func TestPostgreSQLSearchRepository_Creation(t *testing.T) {
	t.Run("creates repository successfully", func(t *testing.T) {
		mockLogger := &testutils.MockLogger{}
		
		// We can't easily test with a real DB connection in unit tests,
		// so we'll just verify the constructor doesn't panic with nil DB
		repo := NewPostgreSQLSearchRepository(nil, mockLogger)
		assert.NotNil(t, repo)
	})
}

// MockCacheManager implements the shared domain CacheManager interface for testing
type MockCacheManager struct {
	mock.Mock
}

func (m *MockCacheManager) Get(ctx context.Context, key string) ([]byte, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockCacheManager) Set(ctx context.Context, key string, value []byte, ttl int) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCacheManager) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCacheManager) Exists(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Bool(0), args.Error(1)
}

func (m *MockCacheManager) Clear(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}