//go:build integration

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"maagi/internal/shared/infrastructure/database"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

type PropertyViewingRepositoryIntegrationTestSuite struct {
	PropertyIntegrationTestSuite
	repository    *PropertyViewingRepository
	property      *propertyDomain.Property
	salesListing  *propertyDomain.SalesListing
	rentalListing *propertyDomain.RentalListing
	viewerID      domain.ID
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) SetupSuite() {
	suite.PropertyIntegrationTestSuite.SetupSuite()
	suite.Ctx = database.ContextWithTenant(suite.Ctx, suite.TenantID.String())
	suite.repository = NewPropertyViewingRepository(suite.Pool)
	// Use the shared viewer ID from the base suite
	suite.viewerID = suite.SharedViewerID
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.PropertyIntegrationTestSuite.TearDownSuite()
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) SetupTest() {
	suite.PropertyIntegrationTestSuite.SetupTest()

	// Create a test property using shared IDs
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	// Create test listings using shared IDs
	salesListing, err := suite.CreateTestSalesListingWithSharedIDs(property.ID)
	require.NoError(suite.T(), err)
	salesRepo := NewSalesListingRepository(suite.Pool)
	err = salesRepo.Create(suite.Ctx, salesListing)
	require.NoError(suite.T(), err)

	rentalListing, err := suite.CreateTestRentalListingWithSharedIDs(property.ID)
	require.NoError(suite.T(), err)
	rentalRepo := NewRentalListingRepository(suite.Pool)
	err = rentalRepo.Create(suite.Ctx, rentalListing)
	require.NoError(suite.T(), err)

	suite.property = property
	suite.salesListing = salesListing
	suite.rentalListing = rentalListing
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestCreatePropertyViewing_Success() {
	viewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, viewing)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), viewing.ID.IsEmpty())
	assert.Equal(suite.T(), propertyDomain.ViewingStatusScheduled, viewing.Status)
	assert.Equal(suite.T(), propertyDomain.ViewingTypeInPerson, viewing.ViewingType)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByID_Success() {
	// Create and save a viewing
	viewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, viewing)
	require.NoError(suite.T(), err)

	// Find the viewing
	found, err := suite.repository.FindByID(suite.Ctx, viewing.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), viewing.ID, found.ID)
	assert.Equal(suite.T(), viewing.ListingID, found.ListingID)
	assert.Equal(suite.T(), viewing.ViewerID, found.ViewerID)
	assert.Equal(suite.T(), "Test Viewer", found.ViewerName)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByID_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.FindByID(suite.Ctx, nonExistentID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save a viewing
	viewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, viewing)
	require.NoError(suite.T(), err)

	// Update the viewing
	viewing.Status = propertyDomain.ViewingStatusConfirmed
	viewing.GroupSize = 3
	viewing.SpecialRequests = "Updated special requests"
	now := time.Now()
	viewing.ConfirmedAt = &now

	err = suite.repository.Update(suite.Ctx, viewing)
	assert.NoError(suite.T(), err)

	// Verify the update
	found, err := suite.repository.FindByID(suite.Ctx, viewing.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusConfirmed, found.Status)
	assert.Equal(suite.T(), 3, found.GroupSize)
	assert.Equal(suite.T(), "Updated special requests", found.SpecialRequests)
	assert.NotNil(suite.T(), found.ConfirmedAt)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByListing_Success() {
	// Create multiple viewings for the same listing
	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)
	viewing1.ViewerName = "First Viewer"

	viewer2ID := domain.NewID()
	viewing2, err := CreateTestPropertyViewing(suite.salesListing.ID, viewer2ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing2.ViewerName = "Second Viewer"

	// Create viewing for different listing
	viewer3ID := domain.NewID()
	viewing3, err := CreateTestPropertyViewing(suite.rentalListing.ID, viewer3ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing3)
	require.NoError(suite.T(), err)

	// Find viewings by listing
	viewings, err := suite.repository.FindByListing(suite.Ctx, suite.salesListing.ID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)

	// Verify they belong to the correct listing
	for _, viewing := range viewings {
		assert.Equal(suite.T(), suite.salesListing.ID, viewing.ListingID)
	}
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByViewer_Success() {
	// Create multiple viewings for the same viewer
	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	viewing2, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.rentalListing.ID)
	require.NoError(suite.T(), err)

	// Create viewing for different viewer
	otherViewerID := domain.NewID()
	viewing3, err := CreateTestPropertyViewing(suite.salesListing.ID, otherViewerID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing3)
	require.NoError(suite.T(), err)

	// Find viewings by viewer
	viewings, err := suite.repository.FindByViewer(suite.Ctx, suite.viewerID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)

	// Verify they belong to the correct viewer
	for _, viewing := range viewings {
		assert.Equal(suite.T(), suite.viewerID, viewing.ViewerID)
		assert.Equal(suite.T(), suite.TenantID, viewing.TenantID)
	}
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindConflicts_Success() {
	// Create a viewing at a specific time
	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	// Set specific time for the viewing
	scheduledTime := time.Now().Add(24 * time.Hour).Truncate(time.Hour) // Tomorrow at the hour
	viewing1.ScheduledAt = scheduledTime
	viewing1.Duration = 60 // 1 hour
	viewing1.Status = propertyDomain.ViewingStatusConfirmed

	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)

	// Test for conflicts - overlapping time
	startTime := scheduledTime.Add(30 * time.Minute).Format(time.RFC3339) // 30 minutes after start
	endTime := scheduledTime.Add(90 * time.Minute).Format(time.RFC3339)   // 90 minutes after start

	conflicts, err := suite.repository.FindConflicts(suite.Ctx, suite.salesListing.ID, startTime, endTime)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), conflicts, 1)
	assert.Equal(suite.T(), viewing1.ID, conflicts[0].ID)

	// Test for no conflicts - non-overlapping time
	startTime2 := scheduledTime.Add(2 * time.Hour).Format(time.RFC3339) // 2 hours after original
	endTime2 := scheduledTime.Add(3 * time.Hour).Format(time.RFC3339)   // 3 hours after original

	conflicts2, err := suite.repository.FindConflicts(suite.Ctx, suite.salesListing.ID, startTime2, endTime2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), conflicts2, 0)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByDate_Success() {
	// Create viewings on different dates using UTC to avoid timezone issues
	today := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
	tomorrow := today.Add(24 * time.Hour)

	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)
	viewing1.ScheduledAt = today.Add(10 * time.Hour) // Today at 10 AM

	viewing2, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.rentalListing.ID)
	require.NoError(suite.T(), err)
	viewing2.ScheduledAt = today.Add(14 * time.Hour) // Today at 2 PM

	viewing3, err := CreateTestPropertyViewing(suite.salesListing.ID, suite.viewerID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing3.ScheduledAt = tomorrow.Add(10 * time.Hour) // Tomorrow at 10 AM

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing3)
	require.NoError(suite.T(), err)

	// Find viewings for today
	todayStr := today.Format("2006-01-02")
	viewings, err := suite.repository.FindByDate(suite.Ctx, todayStr, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)

	// Verify ordering (should be ascending by scheduled time)
	if len(viewings) >= 2 {
		assert.True(suite.T(), viewings[0].ScheduledAt.Before(viewings[1].ScheduledAt) || viewings[0].ScheduledAt.Equal(viewings[1].ScheduledAt))
	}
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByStatus_Success() {
	// Create viewings with different statuses
	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)
	viewing1.Status = propertyDomain.ViewingStatusScheduled

	viewer2ID := domain.NewID()
	viewing2, err := CreateTestPropertyViewing(suite.rentalListing.ID, viewer2ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing2.Status = propertyDomain.ViewingStatusCompleted

	viewer3ID := domain.NewID()
	viewing3, err := CreateTestPropertyViewing(suite.salesListing.ID, viewer3ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing3.Status = propertyDomain.ViewingStatusScheduled

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing3)
	require.NoError(suite.T(), err)

	// Find scheduled viewings
	viewings, total, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.ViewingStatusScheduled, suite.TenantID, 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)
	assert.Equal(suite.T(), int64(2), total)

	// Verify status
	for _, viewing := range viewings {
		assert.Equal(suite.T(), propertyDomain.ViewingStatusScheduled, viewing.Status)
		assert.Equal(suite.T(), suite.TenantID, viewing.TenantID)
	}

	// Find completed viewings
	viewings2, total2, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.ViewingStatusCompleted, suite.TenantID, 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings2, 1)
	assert.Equal(suite.T(), int64(1), total2)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusCompleted, viewings2[0].Status)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindByStatus_WithPagination() {
	// Create 3 scheduled viewings
	for i := 0; i < 3; i++ {
		viewerID := domain.NewID()
		viewing, err := CreateTestPropertyViewing(suite.salesListing.ID, viewerID, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)
		viewing.Status = propertyDomain.ViewingStatusScheduled
		err = suite.repository.Create(suite.Ctx, viewing)
		require.NoError(suite.T(), err)
	}

	// Test pagination
	viewings, total, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.ViewingStatusScheduled, suite.TenantID, 2, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)
	assert.Equal(suite.T(), int64(3), total)

	// Get remaining viewing
	viewings2, total2, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.ViewingStatusScheduled, suite.TenantID, 2, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings2, 1)
	assert.Equal(suite.T(), int64(3), total2)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestFindUpcoming_Success() {
	// Create viewings at different times
	now := time.Now()

	// Past viewing
	pastViewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)
	pastViewing.ScheduledAt = now.Add(-2 * time.Hour)
	pastViewing.Status = propertyDomain.ViewingStatusScheduled

	// Upcoming viewings within 7 days
	viewer2ID := domain.NewID()
	upcomingViewing1, err := CreateTestPropertyViewing(suite.rentalListing.ID, viewer2ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	upcomingViewing1.ScheduledAt = now.Add(2 * 24 * time.Hour) // 2 days from now
	upcomingViewing1.Status = propertyDomain.ViewingStatusConfirmed

	viewer3ID := domain.NewID()
	upcomingViewing2, err := CreateTestPropertyViewing(suite.salesListing.ID, viewer3ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	upcomingViewing2.ScheduledAt = now.Add(5 * 24 * time.Hour) // 5 days from now
	upcomingViewing2.Status = propertyDomain.ViewingStatusScheduled

	// Far future viewing (beyond 7 days)
	viewer4ID := domain.NewID()
	farFutureViewing, err := CreateTestPropertyViewing(suite.salesListing.ID, viewer4ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	farFutureViewing.ScheduledAt = now.Add(10 * 24 * time.Hour) // 10 days from now
	farFutureViewing.Status = propertyDomain.ViewingStatusScheduled

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, pastViewing)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, upcomingViewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, upcomingViewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, farFutureViewing)
	require.NoError(suite.T(), err)

	// Find upcoming viewings within 7 days
	viewings, err := suite.repository.FindUpcoming(suite.Ctx, suite.TenantID, 7)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), viewings, 2)

	// Verify they are properly ordered by scheduled time
	assert.True(suite.T(), viewings[0].ScheduledAt.Before(viewings[1].ScheduledAt) || viewings[0].ScheduledAt.Equal(viewings[1].ScheduledAt))

	// Verify they are all in the future and within the status criteria
	for _, viewing := range viewings {
		assert.True(suite.T(), viewing.ScheduledAt.After(now))
		assert.True(suite.T(), viewing.Status == propertyDomain.ViewingStatusScheduled || viewing.Status == propertyDomain.ViewingStatusConfirmed)
	}
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestGetViewingStats_Success() {
	// Create viewings with different statuses and types
	viewing1, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)
	viewing1.Status = propertyDomain.ViewingStatusCompleted
	viewing1.ViewingType = propertyDomain.ViewingTypeInPerson
	viewing1.Rating = new(int)
	*viewing1.Rating = 5

	viewer2ID := domain.NewID()
	viewing2, err := CreateTestPropertyViewing(suite.rentalListing.ID, viewer2ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing2.Status = propertyDomain.ViewingStatusCancelled
	viewing2.ViewingType = propertyDomain.ViewingTypeVirtual

	viewer3ID := domain.NewID()
	viewing3, err := CreateTestPropertyViewing(suite.salesListing.ID, viewer3ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing3.Status = propertyDomain.ViewingStatusCompleted
	viewing3.ViewingType = propertyDomain.ViewingTypeInPerson
	viewing3.Rating = new(int)
	*viewing3.Rating = 4

	viewer4ID := domain.NewID()
	viewing4, err := CreateTestPropertyViewing(suite.rentalListing.ID, viewer4ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	viewing4.Status = propertyDomain.ViewingStatusNoShow
	viewing4.ViewingType = propertyDomain.ViewingTypeSelf

	// Save all viewings
	err = suite.repository.Create(suite.Ctx, viewing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing3)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, viewing4)
	require.NoError(suite.T(), err)

	// Get stats
	stats, err := suite.repository.GetViewingStats(suite.Ctx, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(4), stats.TotalViewings)
	assert.Equal(suite.T(), int64(2), stats.CompletedViewings)
	assert.Equal(suite.T(), int64(1), stats.CancelledViewings)
	assert.Equal(suite.T(), int64(1), stats.NoShowViewings)
	assert.Equal(suite.T(), 4.5, stats.AverageRating) // Average of 5 and 4

	// Check stats by status
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.ViewingStatusCompleted)
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.ViewingStatusCancelled)
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.ViewingStatusNoShow)
	assert.Equal(suite.T(), int64(2), stats.ByStatus[propertyDomain.ViewingStatusCompleted])
	assert.Equal(suite.T(), int64(1), stats.ByStatus[propertyDomain.ViewingStatusCancelled])
	assert.Equal(suite.T(), int64(1), stats.ByStatus[propertyDomain.ViewingStatusNoShow])

	// Check stats by type
	assert.Contains(suite.T(), stats.ByType, propertyDomain.ViewingTypeInPerson)
	assert.Contains(suite.T(), stats.ByType, propertyDomain.ViewingTypeVirtual)
	assert.Contains(suite.T(), stats.ByType, propertyDomain.ViewingTypeSelf)
	assert.Equal(suite.T(), int64(2), stats.ByType[propertyDomain.ViewingTypeInPerson])
	assert.Equal(suite.T(), int64(1), stats.ByType[propertyDomain.ViewingTypeVirtual])
	assert.Equal(suite.T(), int64(1), stats.ByType[propertyDomain.ViewingTypeSelf])
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save a viewing
	viewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, viewing)
	require.NoError(suite.T(), err)

	// Delete the viewing
	err = suite.repository.Delete(suite.Ctx, viewing.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.FindByID(suite.Ctx, viewing.ID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *PropertyViewingRepositoryIntegrationTestSuite) TestTransactionRollback() {
	viewing, err := suite.CreateTestPropertyViewingWithSharedIDs(suite.salesListing.ID)
	require.NoError(suite.T(), err)

	// Open a pgx tx, enlist Create via ctx, then roll back — the repo's
	// InTenantTx enlists the ambient tx, so the rollback discards the insert.
	tx, err := suite.Pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, viewing)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify viewing was not saved
	found, err := suite.repository.FindByID(suite.Ctx, viewing.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func TestPropertyViewingRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(PropertyViewingRepositoryIntegrationTestSuite))
}
