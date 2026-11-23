package integration_tests

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// TestReportingModuleIntegration runs the entire reporting module integration test suite
func TestReportingModuleIntegration(t *testing.T) {
	// Skip integration tests if running in short mode
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	// Run the main integration test suite
	suite.Run(t, new(ReportingIntegrationTestSuite))
}
