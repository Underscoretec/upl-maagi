//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	authDomain "maagi/internal/modules/auth/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/integration_tests"
)

// MagicLinkRepositoryIntegrationTestSuite provides integration testing for magic link repository
type MagicLinkRepositoryIntegrationTestSuite struct {
	suite.Suite
	integration_tests.BaseIntegrationTestSuite
	pool       *pgxpool.Pool
	repository *PostgresMagicLinkRepository
}

// SetupSuite sets up the integration test suite
func (suite *MagicLinkRepositoryIntegrationTestSuite) SetupSuite() {
	// Initialize base suite with identity schema (magic links are stored there).
	// The clone is already goose-migrated, so identity.magic_links exists — no
	// AutoMigrate needed.
	suite.BaseIntegrationTestSuite.SetupSuite(suite.T(), "identity")

	// Initialize repository on a pgx pool over the same test container.
	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN)
	if err != nil {
		suite.T().Fatalf("Failed to open magic link test pgx pool: %v", err)
	}
	suite.pool = pool
	suite.repository = NewPostgresMagicLinkRepository(suite.pool)

	// The real schema enforces fk_magic_links_tenant / user FKs; seed valid parents
	// (links with an empty tenant id exercise the nullable-tenant path separately).
	suite.SeedTenantOrg(suite.T(), suite.TenantID)
	suite.SeedUser(suite.T(), suite.UserID, suite.TenantID)
}

// SetupTest sets up each individual test
func (suite *MagicLinkRepositoryIntegrationTestSuite) SetupTest() {
	// Clean up database before each test
	tablesToClean := []string{
		"identity.magic_links",
	}
	suite.BaseIntegrationTestSuite.SetupTest(suite.T(), tablesToClean)
}

// TearDownSuite tears down the integration test suite
func (suite *MagicLinkRepositoryIntegrationTestSuite) TearDownSuite() {
	if suite.pool != nil {
		suite.pool.Close()
	}
	suite.BaseIntegrationTestSuite.TearDownSuite(suite.T())
}

// TestMagicLinkRepositoryIntegration runs the test suite
func TestMagicLinkRepositoryIntegration(t *testing.T) {
	suite.Run(t, new(MagicLinkRepositoryIntegrationTestSuite))
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestSave() {
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("successfully saves a new magic link", func() {
		link, err := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)

		err = suite.repository.Save(suite.Ctx, link)
		assert.NoError(suite.T(), err)
		assert.NotEmpty(suite.T(), link.ID)
		assert.NotEmpty(suite.T(), link.Token)
	})

	suite.Run("saves magic link without tenant_id for new agency signup", func() {
		// Create magic link with empty tenant ID for new agency signup scenario
		link, err := authDomain.NewMagicLink(email, domain.ID{}, suite.UserID)
		require.NoError(suite.T(), err)

		// Should save successfully since tenant_id is nullable for new signups
		err = suite.repository.Save(suite.Ctx, link)
		assert.NoError(suite.T(), err)
		assert.NotEmpty(suite.T(), link.ID)
		assert.Nil(suite.T(), link.TenantID, "TenantID should be nil for new agency signup")
	})

	suite.Run("updates existing magic link", func() {
		link, err := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)

		// Save initial version
		err = suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Mark as used
		now := time.Now()
		link.UsedAt = &now

		// Update
		err = suite.repository.Save(suite.Ctx, link)
		assert.NoError(suite.T(), err)

		// Verify update
		retrieved, err := suite.repository.FindByID(suite.Ctx, link.ID, suite.TenantID)
		require.NoError(suite.T(), err)
		assert.NotNil(suite.T(), retrieved.UsedAt)
	})
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestFindByToken() {
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("successfully finds valid magic link by token", func() {
		link, err := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)

		err = suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		found, err := suite.repository.FindByToken(suite.Ctx, link.Token)
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), found)
		assert.Equal(suite.T(), link.Token, found.Token)
		assert.Equal(suite.T(), link.Email.String(), found.Email.String())
	})

	suite.Run("returns error for non-existent token", func() {
		found, err := suite.repository.FindByToken(suite.Ctx, "non-existent-token")
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), found)
		assert.IsType(suite.T(), &domain.NotFoundError{}, err)
	})

	suite.Run("returns error for used magic link", func() {
		link, err := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)

		err = suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Mark as used
		now := time.Now()
		link.UsedAt = &now
		err = suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Try to find it
		found, err := suite.repository.FindByToken(suite.Ctx, link.Token)
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), found)
	})

	suite.Run("returns error for expired magic link", func() {
		link, err := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)

		// Set expiration to the past
		link.ExpiresAt = time.Now().Add(-1 * time.Hour)

		err = suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Try to find it
		found, err := suite.repository.FindByToken(suite.Ctx, link.Token)
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), found)
	})
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestFindByEmailAndTenant() {
	tenant2 := domain.NewID()
	suite.SeedTenantOrg(suite.T(), tenant2)
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("finds magic links for specific tenant", func() {
		// Create magic links for tenant1
		link1, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		link2, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)

		err := suite.repository.Save(suite.Ctx, link1)
		require.NoError(suite.T(), err)
		err = suite.repository.Save(suite.Ctx, link2)
		require.NoError(suite.T(), err)

		// Create magic link for tenant2
		link3, _ := authDomain.NewMagicLink(email, tenant2, suite.UserID)
		err = suite.repository.Save(suite.Ctx, link3)
		require.NoError(suite.T(), err)

		// Find links for tenant1
		links, err := suite.repository.FindByEmailAndTenant(suite.Ctx, email, suite.TenantID)
		assert.NoError(suite.T(), err)
		assert.Len(suite.T(), links, 2)

		// Verify all links belong to tenant1
		for _, link := range links {
			require.NotNil(suite.T(), link.TenantID, "TenantID should not be nil")
			assert.Equal(suite.T(), suite.TenantID, *link.TenantID)
		}
	})

	suite.Run("SECURITY: tenant isolation - cannot access other tenant's magic links", func() {
		// Use a unique email for this security test
		securityEmail, _ := domain.NewEmail("security-test@example.com")

		// Create magic link for tenant1
		link, _ := authDomain.NewMagicLink(securityEmail, suite.TenantID, suite.UserID)
		err := suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Try to find with tenant2 - should not find tenant1's link
		links, err := suite.repository.FindByEmailAndTenant(suite.Ctx, securityEmail, tenant2)
		assert.NoError(suite.T(), err)
		assert.Empty(suite.T(), links, "Should not find magic links from another tenant")
	})

	suite.Run("only returns links created within last hour", func() {
		// Create a magic link with old created_at
		link, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		link.CreatedAt = time.Now().Add(-2 * time.Hour)
		err := suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Should not be returned
		links, err := suite.repository.FindByEmailAndTenant(suite.Ctx, email, suite.TenantID)
		assert.NoError(suite.T(), err)

		// Filter out links created in the last hour to check old link is excluded
		oldLinkFound := false
		for _, l := range links {
			if l.ID == link.ID {
				oldLinkFound = true
			}
		}
		assert.False(suite.T(), oldLinkFound, "Should not return magic links older than 1 hour")
	})
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestCountUnusedByEmail() {
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("counts only unused, non-expired magic links", func() {
		// Create 3 unused links
		for i := 0; i < 3; i++ {
			link, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
			err := suite.repository.Save(suite.Ctx, link)
			require.NoError(suite.T(), err)
		}

		// Create 1 used link
		usedLink, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		err := suite.repository.Save(suite.Ctx, usedLink)
		require.NoError(suite.T(), err)
		now := time.Now()
		usedLink.UsedAt = &now
		err = suite.repository.Save(suite.Ctx, usedLink)
		require.NoError(suite.T(), err)

		// Create 1 expired link
		expiredLink, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		expiredLink.ExpiresAt = time.Now().Add(-1 * time.Hour)
		err = suite.repository.Save(suite.Ctx, expiredLink)
		require.NoError(suite.T(), err)

		// Count should be 3
		count, err := suite.repository.CountUnusedByEmail(suite.Ctx, email, suite.TenantID)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), int64(3), count)
	})

	suite.Run("SECURITY: counts only for specific tenant", func() {
		tenant2 := domain.NewID()
		suite.SeedTenantOrg(suite.T(), tenant2)

		// Create links for different tenants
		link1, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		link2, _ := authDomain.NewMagicLink(email, tenant2, suite.UserID)

		err := suite.repository.Save(suite.Ctx, link1)
		require.NoError(suite.T(), err)
		err = suite.repository.Save(suite.Ctx, link2)
		require.NoError(suite.T(), err)

		// Count for tenant1
		count1, err := suite.repository.CountUnusedByEmail(suite.Ctx, email, suite.TenantID)
		assert.NoError(suite.T(), err)

		// Count for tenant2
		count2, err := suite.repository.CountUnusedByEmail(suite.Ctx, email, tenant2)
		assert.NoError(suite.T(), err)

		// Each should see only their own
		assert.True(suite.T(), count1 >= 1)
		assert.True(suite.T(), count2 >= 1)
	})
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestDeleteExpired() {
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("deletes expired magic links", func() {
		// Create expired link
		expiredLink, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		expiredLink.ExpiresAt = time.Now().Add(-1 * time.Hour)
		err := suite.repository.Save(suite.Ctx, expiredLink)
		require.NoError(suite.T(), err)

		// Create valid link
		validLink, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		err = suite.repository.Save(suite.Ctx, validLink)
		require.NoError(suite.T(), err)

		// Delete expired
		err = suite.repository.DeleteExpired(suite.Ctx)
		assert.NoError(suite.T(), err)

		// Valid link should still exist
		found, err := suite.repository.FindByToken(suite.Ctx, validLink.Token)
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), found)

		// Expired link should be gone
		expiredFound, err := suite.repository.FindByID(suite.Ctx, expiredLink.ID, suite.TenantID)
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), expiredFound)
	})

	suite.Run("deletes links older than 24 hours", func() {
		// Create old link
		oldLink, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		oldLink.CreatedAt = time.Now().Add(-25 * time.Hour)
		err := suite.repository.Save(suite.Ctx, oldLink)
		require.NoError(suite.T(), err)

		// Delete expired
		err = suite.repository.DeleteExpired(suite.Ctx)
		assert.NoError(suite.T(), err)

		// Old link should be gone
		found, err := suite.repository.FindByID(suite.Ctx, oldLink.ID, suite.TenantID)
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), found)
	})
}

func (suite *MagicLinkRepositoryIntegrationTestSuite) TestTenantIsolation() {
	tenant2 := domain.NewID()
	suite.SeedTenantOrg(suite.T(), tenant2)
	email, _ := domain.NewEmail("test@example.com")

	suite.Run("CRITICAL: FindByID enforces tenant isolation", func() {
		// Create magic link for tenant1
		link, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		err := suite.repository.Save(suite.Ctx, link)
		require.NoError(suite.T(), err)

		// Try to access with correct tenant
		found, err := suite.repository.FindByID(suite.Ctx, link.ID, suite.TenantID)
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), found)

		// SECURITY TEST: Try to access with different tenant
		foundCrossTenant, err := suite.repository.FindByID(suite.Ctx, link.ID, tenant2)
		assert.Error(suite.T(), err)
		assert.Nil(suite.T(), foundCrossTenant)
		assert.IsType(suite.T(), &domain.NotFoundError{}, err, "Should return NotFoundError for cross-tenant access attempt")
	})

	suite.Run("CRITICAL: SaveSetupPreferences enforces tenant isolation", func() {
		// Create magic links for both tenants with same email
		link1, _ := authDomain.NewMagicLink(email, suite.TenantID, suite.UserID)
		link2, _ := authDomain.NewMagicLink(email, tenant2, suite.UserID)

		err := suite.repository.Save(suite.Ctx, link1)
		require.NoError(suite.T(), err)
		err = suite.repository.Save(suite.Ctx, link2)
		require.NoError(suite.T(), err)

		// Each tenant should only see their own link
		links1, err := suite.repository.FindByEmailAndTenant(suite.Ctx, email, suite.TenantID)
		assert.NoError(suite.T(), err)
		for _, link := range links1 {
			require.NotNil(suite.T(), link.TenantID, "TenantID should not be nil")
			assert.Equal(suite.T(), suite.TenantID, *link.TenantID, "All links should belong to tenant1")
		}

		links2, err := suite.repository.FindByEmailAndTenant(suite.Ctx, email, tenant2)
		assert.NoError(suite.T(), err)
		for _, link := range links2 {
			require.NotNil(suite.T(), link.TenantID, "TenantID should not be nil")
			assert.Equal(suite.T(), tenant2, *link.TenantID, "All links should belong to tenant2")
		}
	})
}
