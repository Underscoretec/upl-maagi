package handlers

import "github.com/gin-gonic/gin"

// FinancialReportsProvider is the consumer-owned port for the financial reporting
// reads that live under /api/v1/reporting/* (financial-summary, financial-report,
// agent-performance, anomalies, transaction-stats, commission-stats).
//
// Phase 7 API-namespace cleanup: the reporting module is the SINGLE owner/registrant
// of the /api/v1/reporting prefix. The financial module used to register these
// routes there too (two-owner collision). Now reporting registers them and
// delegates execution to this provider, which the financial module satisfies and
// wires in after startup (financial priority 10 starts after reporting priority 3 —
// same pattern as CollectionRateReader). The financial module's
// *ReportingHandler satisfies this interface directly.
type FinancialReportsProvider interface {
	GetFinancialSummary(c *gin.Context)
	GenerateFinancialReport(c *gin.Context)
	GetAgentPerformanceRanking(c *gin.Context)
	DetectAnomalies(c *gin.Context)
	GetTransactionStats(c *gin.Context)
	GetCommissionStats(c *gin.Context)
}
